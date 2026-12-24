package organizer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDeleteFolder(t *testing.T) {
	for _, mode := range []string{"empty", "cancel", "approve", "replaced"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "Élő album")
			if err := os.Mkdir(path, 0700); err != nil {
				t.Fatal(err)
			}
			c, err := ScanCatalog(root)
			if err != nil {
				t.Fatal(err)
			}
			if got, err := c.FolderPath(1); err != nil || got != path {
				t.Fatal(got, err)
			}
			// Populate after scanning so stale catalog contents cannot bypass confirmation.
			file := filepath.Join(path, ".hidden")
			if mode != "empty" {
				if err := os.WriteFile(file, []byte("keep"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			asked := false
			deleted, err := c.DeleteFolders([]int{1}, func(paths []string, nonempty int) (bool, error) {
				folder := paths[0]
				asked = true
				if folder != path {
					t.Fatal(folder)
				}
				if mode == "replaced" {
					if err := os.Rename(path, path+"-old"); err != nil {
						t.Fatal(err)
					}
					if err := os.Mkdir(path, 0700); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(file, []byte("keep"), 0600); err != nil {
						t.Fatal(err)
					}
				}
				return mode != "cancel", nil
			})
			if asked != (mode != "empty") || (deleted == 1) != (mode == "empty" || mode == "approve") || (err != nil) != (mode == "replaced") {
				t.Fatal(asked, deleted, err)
			}
			if deleted == 1 {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Fatal(err)
				}
			} else if data, err := os.ReadFile(file); err != nil || string(data) != "keep" {
				t.Fatal(err)
			}
		})
	}
}

func TestDeleteFolderRejectsInvalidTargets(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "song.mp3"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	c, err := ScanCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []int{-1, 0, 1, 2} {
		deleted, err := c.DeleteFolders([]int{id}, func([]string, int) (bool, error) { t.Fatal("unexpected confirmation"); return true, nil })
		if deleted != 0 || err == nil {
			t.Fatal(id, err)
		}
	}
}

func TestDeleteFolderGroup(t *testing.T) {
	for _, mode := range []string{"empty", "cancel", "approve", "changed"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			for _, name := range []string{"A", "B", "C"} {
				if err := os.Mkdir(filepath.Join(root, name), 0700); err != nil {
					t.Fatal(err)
				}
			}
			c, err := ScanCatalog(root)
			if err != nil {
				t.Fatal(err)
			}
			if mode != "empty" {
				if err = os.WriteFile(filepath.Join(root, "B", "track.mp3"), []byte("track"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			calls := 0
			n, err := c.DeleteFolders([]int{1, 2, 1}, func(paths []string, nonempty int) (bool, error) {
				calls++
				if nonempty != 1 || len(paths) != 2 || paths[1] != filepath.Join(root, "B") {
					t.Fatal(paths, nonempty)
				}
				if mode == "changed" {
					if err := os.Rename(paths[1], paths[1]+"-old"); err != nil {
						t.Fatal(err)
					}
					if err := os.Mkdir(paths[1], 0700); err != nil {
						t.Fatal(err)
					}
				}
				return mode != "cancel", nil
			})
			if (mode == "empty" && calls != 0) || (mode != "empty" && calls != 1) {
				t.Fatal(calls)
			}
			if (err != nil) != (mode == "changed") {
				t.Fatal(err)
			}
			expected := 0
			if mode == "empty" || mode == "approve" {
				expected = 2
			}
			if n != expected {
				t.Fatal(n, err)
			}
			for _, name := range []string{"A", "B", "C"} {
				_, err := os.Stat(filepath.Join(root, name))
				if os.IsNotExist(err) != (expected == 2 && name != "C") {
					t.Fatal(name, err)
				}
			}
		})
	}
}
