//go:build !windows && !linux

package organizer

import "os"

func moveNew(from, to string) error {
	if err := os.Link(from, to); err != nil {
		return err
	}
	return os.Remove(from)
}
