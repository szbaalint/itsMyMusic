package organizer

import "golang.org/x/sys/windows"

func moveNew(from, to string) error {
	src, err := windows.UTF16PtrFromString(from)
	if err != nil {
		return err
	}
	dst, err := windows.UTF16PtrFromString(to)
	if err != nil {
		return err
	}
	// No REPLACE_EXISTING or cross-volume copy.
	return windows.MoveFileEx(src, dst, 0)
}
