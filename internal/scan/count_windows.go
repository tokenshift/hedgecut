package scan

import (
	"encoding/binary"
	"errors"
	"os"
	"unicode/utf16"

	"golang.org/x/sys/windows"
)

// Offsets into a FILE_ID_EXTD_DIR_INFO record.
const (
	nextEntryOffset = 0
	endOfFileOffset = 40
	attributesOff   = 56
	nameLengthOff   = 60
	fileIDOffset    = 72
	nameOffset      = 88
)

// list reads the entries of the folder at path for Count. A Windows listing
// reports each file's ID but not its link count, so every file's ID is
// recorded, which finds hard links without opening any file. Reparse points
// (links, junctions, and mounted folders) count as themselves and aren't
// followed.
func list(path string) ([]item, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(p, windows.FILE_LIST_DIRECTORY,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	// The folder is only read, so a close error loses nothing.
	defer func() { _ = windows.CloseHandle(h) }()
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(h, &info); err != nil {
		return nil, &os.PathError{Op: "stat", Path: path, Err: err}
	}
	volume := uint64(info.VolumeSerialNumber)

	var items []item
	buf := make([]byte, 64<<10)
	for {
		err := windows.GetFileInformationByHandleEx(h, windows.FileIdExtdDirectoryInfo, &buf[0], uint32(len(buf)))
		if errors.Is(err, windows.ERROR_NO_MORE_FILES) {
			return items, nil
		}
		if err != nil {
			return nil, &os.PathError{Op: "readdir", Path: path, Err: err}
		}
		for rec := buf; ; {
			if it, ok := parseRecord(rec, volume); ok {
				items = append(items, it)
			}
			next := binary.LittleEndian.Uint32(rec[nextEntryOffset:])
			if next == 0 {
				break
			}
			rec = rec[next:]
		}
	}
}

// parseRecord returns the item for one FILE_ID_EXTD_DIR_INFO record, and
// false for the "." and ".." entries.
func parseRecord(rec []byte, volume uint64) (item, bool) {
	n := binary.LittleEndian.Uint32(rec[nameLengthOff:]) / 2
	name := make([]uint16, n)
	for i := range name {
		name[i] = binary.LittleEndian.Uint16(rec[nameOffset+2*i:])
	}
	it := item{name: string(utf16.Decode(name))}
	if it.name == "." || it.name == ".." {
		return item{}, false
	}
	attrs := binary.LittleEndian.Uint32(rec[attributesOff:])
	it.hidden = hiddenBy(it.name, attrs)
	reparse := attrs&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0
	it.size = int64(binary.LittleEndian.Uint64(rec[endOfFileOffset:]))
	switch {
	case attrs&windows.FILE_ATTRIBUTE_DIRECTORY != 0 && !reparse:
		it.dir, it.size = true, 0
	case !reparse && attrs&windows.FILE_ATTRIBUTE_DIRECTORY == 0:
		id := fileID{volume: volume, file: [2]uint64{
			binary.LittleEndian.Uint64(rec[fileIDOffset:]),
			binary.LittleEndian.Uint64(rec[fileIDOffset+8:]),
		}}
		// Filesystems without stable file IDs, such as FAT, may report zero.
		if id.file != [2]uint64{} {
			it.id, it.hasID = id, true
		}
	}
	return it, true
}

// rootDevice returns 0: folders mounted inside others are reparse points,
// which list reports as links, so no device check is needed on Windows.
func rootDevice(string) uint64 {
	return 0
}
