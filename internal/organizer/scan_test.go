package organizer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLinkCycle(t *testing.T) {
	root := t.TempDir()
	if err := os.Symlink(root, filepath.Join(root, "loop")); err != nil {
		t.Skip(err)
	}
	n, err := load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(n.children) != 1 || n.children[0].directory() {
		t.Fatal("followed directory link")
	}
}
