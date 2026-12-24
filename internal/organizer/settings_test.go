package organizer

import (
	"path/filepath"
	"testing"
)

func TestLastFolder(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	if LastFolder() != "" {
		t.Fatal("unexpected saved path")
	}
	for _, name := range []string{"Élő zene", "Jazz"} {
		path := filepath.Join(dir, name)
		if err := SaveFolder(path); err != nil {
			t.Fatal(err)
		}
		if LastFolder() != path {
			t.Fatal(LastFolder())
		}
	}
}
