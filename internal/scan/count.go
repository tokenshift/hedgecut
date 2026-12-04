package scan

import (
	"context"
	"path/filepath"
	"slices"
	"time"
)

// reportInterval is the least time between progress reports from Count.
const reportInterval = 100 * time.Millisecond

// Size is a folder's total size.
type Size struct {
	Bytes int64
	// Partial reports that some of the folder's contents couldn't be read,
	// so Bytes is a lower bound.
	Partial bool
	// Elsewhere reports that the folder is on another filesystem than its
	// parent, so it wasn't counted.
	Elsewhere bool
}

// Progress is what Count has found since its last report.
type Progress struct {
	// Items is how many entries this run has examined so far.
	Items int
	// Done holds the folders finished since the last report, by path.
	Done map[string]Size
	// Running holds the unfinished folders on the current path, root first,
	// with the bytes counted in each so far.
	Running []Running
}

// Running is an unfinished folder's total so far.
type Running struct {
	Path  string
	Bytes int64
}

// Links records the files counted so far that may have other hard links, so
// each is counted only once. The zero value is empty and ready to use. It
// isn't safe for concurrent use.
type Links struct {
	ids map[fileID]struct{}
}

// fileID identifies a file across its hard links: a device or volume, and
// the file's number on it, which is 128 bits on Windows.
type fileID struct {
	volume uint64
	file   [2]uint64
}

// item is one entry of a folder, as Count needs it.
type item struct {
	name string
	// dir reports a folder to count into; links are never followed.
	dir  bool
	size int64
	// device is the filesystem a folder is on.
	device uint64
	// id is set for a file that may have other hard links.
	id    fileID
	hasID bool
	// err is set if the entry's details couldn't be read.
	err error
	// hidden reports a hidden entry, as for List, which is counted after its
	// folder's other entries.
	hidden bool
}

// frame is a folder being counted.
type frame struct {
	path    string
	device  uint64
	items   []item
	next    int
	bytes   int64
	partial bool
	// ids are the hard-linked files met directly in this folder, which a
	// stop forgets, since this folder's total is then thrown away.
	ids []fileID
}

// Count adds up the size of every folder beneath root, root included,
// reading only metadata. Links aren't followed, a file with several hard
// links counts once, and a folder on another filesystem isn't counted into.
// Within each folder, hidden entries are counted after the others, so the
// sizes of visible folders are finished first.
// Folders in done, finished by an earlier Count, aren't counted again; links
// holds the hard-linked files they contain. Count calls report as it goes,
// at most every reportInterval, and once at the end. It returns early, with
// stopped set, when ctx is cancelled.
func Count(ctx context.Context, root string, done map[string]Size, links *Links, report func(Progress)) (stopped bool) {
	return count(ctx, root, done, links, report, list)
}

// count is Count, listing folders with listFolder.
func count(ctx context.Context, root string, done map[string]Size, links *Links, report func(Progress), listFolder func(string) ([]item, error)) bool {
	if links.ids == nil {
		links.ids = make(map[fileID]struct{})
	}
	p := Progress{Done: make(map[string]Size)}
	push := func(stack []*frame, path string, device uint64) []*frame {
		items, err := listFolder(path)
		slices.SortStableFunc(items, func(a, b item) int {
			switch {
			case a.hidden == b.hidden:
				return 0
			case b.hidden:
				return -1
			}
			return 1
		})
		return append(stack, &frame{path: path, device: device, items: items, partial: err != nil})
	}
	stack := push(nil, root, rootDevice(root))
	last := time.Now()
	send := func() {
		p.Running = p.Running[:0:0]
		for _, f := range stack {
			p.Running = append(p.Running, Running{Path: f.path, Bytes: f.bytes})
		}
		report(p)
		p.Done = make(map[string]Size)
		last = time.Now()
	}
	for len(stack) > 0 {
		if ctx.Err() != nil {
			for _, f := range stack {
				for _, id := range f.ids {
					delete(links.ids, id)
				}
			}
			send()
			return true
		}
		f := stack[len(stack)-1]
		if f.next == len(f.items) {
			stack = stack[:len(stack)-1]
			size := Size{Bytes: f.bytes, Partial: f.partial}
			p.Done[f.path] = size
			if len(stack) > 0 {
				stack[len(stack)-1].add(size)
			}
			continue
		}
		it := f.items[f.next]
		f.next++
		p.Items++
		switch {
		case it.err != nil:
			f.partial = true
		case it.dir:
			path := filepath.Join(f.path, it.name)
			if size, ok := done[path]; ok {
				f.add(size)
			} else if it.device != f.device {
				p.Done[path] = Size{Elsewhere: true}
			} else {
				stack = push(stack, path, it.device)
			}
		case it.hasID:
			if _, seen := links.ids[it.id]; seen {
				break
			}
			links.ids[it.id] = struct{}{}
			f.ids = append(f.ids, it.id)
			f.bytes += it.size
		default:
			f.bytes += it.size
		}
		if time.Since(last) >= reportInterval {
			send()
		}
	}
	send()
	return false
}

// add adds a finished subfolder's size to f.
func (f *frame) add(size Size) {
	f.bytes += size.Bytes
	f.partial = f.partial || size.Partial
}
