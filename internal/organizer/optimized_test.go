package organizer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFolderFlags(t *testing.T) {
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("AppData", config)
	root := t.TempDir()
	scan := func() *Catalog {
		c, err := ScanCatalog(root)
		if err != nil {
			t.Fatal(err)
		}
		if err = c.LoadFlags(); err != nil {
			t.Fatal(err)
		}
		return c
	}
	if scan().Library.Entries[0].Optimized {
		t.Fatal("new folder is marked")
	}
	plan := &Plan{root: root}
	for _, album := range []string{"One", "Two", "Skipped"} {
		source := album + ".txt"
		path := filepath.Join(root, source)
		if err := os.WriteFile(path, []byte("file"), 0600); err != nil {
			t.Fatal(err)
		}
		info, err := os.Lstat(path)
		if err != nil {
			t.Fatal(err)
		}
		item := Proposal{Source: source, Target: filepath.Join("Artist", album, source), original: info}
		if album == "Skipped" {
			item.Reason = "skip"
		}
		plan.Items = append(plan.Items, item)
	}
	if result := plan.ApplyAndMark(); result.Moved != 2 || result.Warning != "" || result.Error != "" {
		t.Fatal(result)
	}
	c := scan()
	ids := map[string]int{}
	for _, e := range c.Library.Entries {
		ids[e.Name] = e.ID
		if e.Optimized != (e.Name == "Artist" || e.Name == "One" || e.Name == "Two") {
			t.Fatal(e)
		}
	}
	if err := c.SetOptimized(ids["One"], false); err != nil {
		t.Fatal(err)
	}
	if err := c.SetOptimized(ids["Artist"], false); err != nil {
		t.Fatal(err)
	}
	if err := c.SetOptimized(ids["Skipped.txt"], true); err == nil {
		t.Fatal("marked a file")
	}
	c = scan()
	if c.Library.Entries[ids["One"]].Optimized || !c.Library.Entries[ids["Two"]].Optimized || c.Library.Entries[ids["Artist"]].Optimized {
		t.Fatal(c.Library)
	}
}
