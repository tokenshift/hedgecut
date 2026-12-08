package scan

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// reportInterval is the least time between progress reports from Count.
const reportInterval = 100 * time.Millisecond

// Size is a folder's total size.
type Size struct {
	Bytes int64
	// Unread is how many entries beneath the folder couldn't be read.
	Unread int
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

// Partial reports that some of the folder's contents couldn't be read, so
// Bytes is a lower bound.
func (s Size) Partial() bool {
	return s.Unread > 0
}

// Running is an unfinished folder's total so far.
type Running struct {
	Path  string
	Bytes int64
}

// Links records the files counted so far that may have other hard links, so
// each is counted only once, and the folder each was counted in. The zero
// value is empty and ready to use. It isn't safe for concurrent use.
type Links struct {
	ids map[fileID]int32
	// folders holds the folders that ids index, each once.
	folders []string
	// folder indexes folders by path.
	folder map[string]int32
}

// add records id as counted in the folder at path, reporting false if it was
// already counted.
func (l *Links) add(id fileID, path string) bool {
	if _, seen := l.ids[id]; seen {
		return false
	}
	if l.ids == nil {
		l.ids, l.folder = make(map[fileID]int32), make(map[string]int32)
	}
	i, ok := l.folder[path]
	if !ok {
		i = int32(len(l.folders))
		l.folders = append(l.folders, path)
		l.folder[path] = i
	}
	l.ids[id] = i
	return true
}

// Forget forgets the files counted at or beneath dir, so counting dir again
// counts them as a first count would.
func (l *Links) Forget(dir string) {
	l.forget(func(path string) bool { return Within(path, dir) })
}

// Retain forgets the files counted outside dir, keeping those at or beneath
// it.
func (l *Links) Retain(dir string) {
	l.forget(func(path string) bool { return !Within(path, dir) })
}

// forget forgets the files counted in the folders gone reports.
func (l *Links) forget(gone func(path string) bool) {
	forgotten := make(map[int32]bool)
	for path, i := range l.folder {
		if gone(path) {
			forgotten[i] = true
			delete(l.folder, path)
		}
	}
	if len(forgotten) == 0 {
		return
	}
	for id, i := range l.ids {
		if forgotten[i] {
			delete(l.ids, id)
		}
	}
}

// Within reports whether path is dir or beneath it.
func Within(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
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
	path   string
	device uint64
	items  []item
	next   int
	bytes  int64
	unread int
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
// holds the hard-linked files they contain. A root that doesn't exist counts
// as empty, not unread, and one that can't be listed still includes the
// folders in done directly beneath it. Count calls report as it goes,
// at most every reportInterval, and once at the end. It returns early, with
// stopped set, when ctx is cancelled.
func Count(ctx context.Context, root string, done map[string]Size, links *Links, report func(Progress)) (stopped bool) {
	return count(ctx, root, done, links, report, list)
}

// count is Count, listing folders with listFolder.
func count(ctx context.Context, root string, done map[string]Size, links *Links, report func(Progress), listFolder func(string) ([]item, error)) bool {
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
		// A root that can't be listed still holds the finished folders
		// beneath it, such as the root a parent was moved up from.
		if err != nil && len(stack) == 0 {
			for p := range done {
				if filepath.Dir(p) == path && p != path {
					items = append(items, item{name: filepath.Base(p), dir: true, device: device})
				}
			}
		}
		f := &frame{path: path, device: device, items: items}
		// A root that no longer exists is empty, as it is to its parent,
		// where a fresh count wouldn't find it at all.
		if err != nil && (len(stack) > 0 || !errors.Is(err, fs.ErrNotExist)) {
			f.unread = 1
		}
		return append(stack, f)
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
			size := Size{Bytes: f.bytes, Unread: f.unread}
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
			f.unread++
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
			if !links.add(it.id, f.path) {
				break
			}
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
	f.unread += size.Unread
}
