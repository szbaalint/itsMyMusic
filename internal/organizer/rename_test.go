package organizer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRename(t *testing.T) {
	config := t.TempDir()
	t.Setenv("APPDATA", config)
	t.Setenv("XDG_CONFIG_HOME", config)
	root := t.TempDir()
	album := filepath.Join(root, "album")
	if err := os.Mkdir(album, 0700); err != nil {
		t.Fatal(err)
	}
	track := filepath.Join(album, "old.mp3")
	if err := os.WriteFile(track, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := savePlaylists([]Playlist{{Tracks: []string{track}}}); err != nil {
		t.Fatal(err)
	}
	scan := func() *Catalog {
		c, err := ScanCatalog(root)
		if err != nil {
			t.Fatal(err)
		}
		if err := c.LoadFlags(); err != nil {
			t.Fatal(err)
		}
		return c
	}
	c := scan()
	if err := c.SetOptimized(1, true); err != nil {
		t.Fatal(err)
	}
	if warning, err := c.Rename(1, "Élő album"); err != nil || warning != "" {
		t.Fatal(warning, err)
	}
	c = scan()
	if !c.Library.Entries[1].Optimized {
		t.Fatal("lost folder flag")
	}
	if warning, err := c.Rename(2, "Új cím.mp3"); err != nil || warning != "" {
		t.Fatal(warning, err)
	}
	target := filepath.Join(root, "Élő album", "Új cím.mp3")
	if data, err := os.ReadFile(target); err != nil || string(data) != "original" {
		t.Fatal(string(data), err)
	}
	lists, err := Playlists()
	if err != nil || lists[0].Tracks[0] != target {
		t.Fatal(lists, err)
	}
}

func TestRenameRejectsInvalidTargets(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "source")
	if err := os.WriteFile(path, []byte("source"), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := ScanCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Rename(0, "other"); err == nil {
		t.Fatal("renamed root")
	}
	for _, name := range []string{"", ".", "..", "../escape", `a\b`, "x:y", "a?", "*.txt", "x|", "<x>", "x\"", "x\x00", "x\n", "CON", "nul.txt", "LPT1", "aux.", "a ", "a.", strings.Repeat("x", 256)} {
		if _, err := c.Rename(1, name); err == nil {
			t.Fatalf("accepted %q", name)
		}
	}
	// Targets created after the scan must also be protected.
	if err := os.Mkdir(filepath.Join(root, "folder"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "file"), []byte("file"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"folder", "file"} {
		if _, err := c.Rename(1, name); err == nil || !strings.Contains(err.Error(), "már létezik") {
			t.Fatal(name, err)
		}
	}
	for _, name := range []string{"source", "file"} {
		if data, err := os.ReadFile(filepath.Join(root, name)); err != nil || string(data) != name {
			t.Fatal(name, err)
		}
	}
}
