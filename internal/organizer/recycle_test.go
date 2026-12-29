package organizer

import (
	"os"
	"path/filepath"
	"testing"
)

// Keep test deletions out of the user's real Recycle Bin.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "imm-test-bin-*")
	if err != nil {
		panic(err)
	}
	recycle = func(path string) error {
		entry, err := os.MkdirTemp(dir, "entry-*")
		if err != nil {
			return err
		}
		return os.Rename(path, filepath.Join(entry, filepath.Base(path)))
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
