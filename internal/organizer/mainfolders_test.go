package organizer

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestMainFolderHistory(t *testing.T) {
	prefs := testPreferences(t)
	root := t.TempDir()
	sampleTrack(t, filepath.Join(root, "input.mp3"))
	c, err := ScanCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	p, err := c.PlanCollection([]int{0}, "Skipped")
	if err != nil {
		t.Fatal(err)
	}
	if err = p.Retarget(true, "Álbum", false, false); err != nil {
		t.Fatal(err)
	}
	if names, err := mainFolderHistory(); err != nil || len(names) != 0 {
		t.Fatal(names, err)
	}
	if result := p.ApplyAndMark(); result.Moved != 1 || result.Error != "" || result.Warning != "" {
		t.Fatal(result)
	}
	if names, err := mainFolderHistory(); err != nil || !slices.Equal(names, []string{"Álbum"}) {
		t.Fatal(names, err)
	}
	for _, name := range []string{"Singles", "ÁLBUM"} {
		if err = rememberMainFolder(name); err != nil {
			t.Fatal(err)
		}
	}
	prefs.Home = t.TempDir()
	if err = SavePreferences(prefs); err != nil {
		t.Fatal(err)
	}
	next := previewRoot(t, root)
	if !slices.Equal(next.MainFolders, []string{"Álbum", "Singles"}) {
		t.Fatal(next.MainFolders)
	}
}

func TestFailedMoveDoesNotRememberMainFolder(t *testing.T) {
	testPreferences(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "track.mp3")
	sampleTrack(t, path)
	p := previewRoot(t, dir)
	if err := p.Retarget(true, "Failed", true, false); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if result := p.ApplyAndMark(); result.Error == "" {
		t.Fatal(result)
	}
	if names, err := mainFolderHistory(); err != nil || len(names) != 0 {
		t.Fatal(names, err)
	}
}
