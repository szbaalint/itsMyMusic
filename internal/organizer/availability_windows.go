package organizer

import (
	"os"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"

	"itsMyMusic/internal/metadata"
)

var placeholderState = windows.NewLazySystemDLL("cldapi.dll").NewProc("CfGetPlaceholderStateFromAttributeTag")

func init() {
	folderStamp = func(info os.FileInfo) int64 {
		if data, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
			return data.CreationTime.Nanoseconds()
		}
		return 0
	}
	availability = windowsAvailability
	openPlaybackFile = func(path string) (*os.File, error) { return openSharedTrack(path, 0) }
	readResident = func(path string) (metadata.Tags, error) {
		f, err := openSharedTrack(path, windows.FILE_FLAG_OPEN_NO_RECALL)
		if err != nil {
			return metadata.Tags{}, err
		}
		defer f.Close()
		return metadata.ReadFile(f, path)
	}
}

// Permit renaming an open track while the player holds a read handle.
func openSharedTrack(path string, flags uint32) (*os.File, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, flags, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(h), path), nil
}

func windowsAvailability(path string, info os.FileInfo) string {
	var attrs, tag uint32
	if info != nil {
		data, ok := info.Sys().(*syscall.Win32FileAttributeData)
		if !ok {
			return unknown
		}
		attrs = data.FileAttributes
	}
	const recall = windows.FILE_ATTRIBUTE_OFFLINE | windows.FILE_ATTRIBUTE_RECALL_ON_OPEN | windows.FILE_ATTRIBUTE_RECALL_ON_DATA_ACCESS
	if attrs&recall != 0 {
		return cloud
	}
	// FindFirstFile returns the reparse tag without opening the audio stream.
	// Recheck immediately before a background read, even for an ordinary file.
	if info == nil || attrs&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		name, err := windows.UTF16PtrFromString(path)
		if err != nil {
			return unknown
		}
		var data windows.Win32finddata
		h, err := windows.FindFirstFile(name, &data)
		if err != nil {
			return unknown
		}
		windows.FindClose(h)
		attrs, tag = data.FileAttributes, data.Reserved0
	}
	if attrs&windows.FILE_ATTRIBUTE_DIRECTORY != 0 && (info == nil || !info.IsDir()) {
		return unknown
	}
	if attrs&recall != 0 {
		return cloud
	}
	if attrs&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		if placeholderState.Find() != nil {
			return unknown
		}
		state, _, _ := placeholderState.Call(uintptr(attrs), uintptr(tag))
		const placeholder, partial, partiallyOnDisk = 1, 0x10, 0x20
		if uint32(state) == 0xffffffff || state&placeholder == 0 {
			return unknown
		}
		if state&(partial|partiallyOnDisk) != 0 {
			return cloud
		}
		return local
	}
	root, err := windows.UTF16PtrFromString(filepath.VolumeName(path) + "\\")
	if err != nil {
		return unknown
	}
	switch windows.GetDriveType(root) {
	case windows.DRIVE_FIXED, windows.DRIVE_REMOVABLE, windows.DRIVE_CDROM, windows.DRIVE_RAMDISK:
		return local
	}
	return unknown
}
