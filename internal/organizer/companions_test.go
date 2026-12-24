package organizer

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestCompanionFollowsAlbum(t *testing.T) {
	dir := t.TempDir()
	sampleTrack(t, filepath.Join(dir, "song.mp3"))
	from := filepath.Join(dir, "cover.jpg")
	if err := os.WriteFile(from, []byte("cover"), 0600); err != nil {
		t.Fatal(err)
	}
	p := previewRoot(t, dir)
	if p.Count != 2 || len(p.Choices) != 1 {
		t.Fatal(p)
	}
	if _, err := os.Stat(from); err != nil {
		t.Fatal(err)
	}
	if result := p.Apply(); result.Moved != 2 || result.Error != "" {
		t.Fatal(result)
	}
	if _, err := os.Stat(from); !os.IsNotExist(err) {
		t.Fatal("original companion still present")
	}
	data, err := os.ReadFile(filepath.Join(dir, "VA", "[ABC] Album (2023)", "cover.jpg"))
	if err != nil || string(data) != "cover" {
		t.Fatal(err, string(data))
	}
}

func TestChoiceAndConflict(t *testing.T) {
	dir := t.TempDir()
	data := sampleTrack(t, filepath.Join(dir, "one.mp3"))
	if err := os.WriteFile(filepath.Join(dir, "two.mp3"), bytes.Replace(data, []byte("Album"), []byte("Other"), 1), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	p := previewRoot(t, dir)
	if len(p.Choices) != 1 || len(p.Choices[0].Albums) != 2 || p.Count != 2 {
		t.Fatal(p)
	}
	if err := p.ChooseAlbum(0, 2); err == nil {
		t.Fatal("invalid choice accepted")
	}
	if err := p.ChooseAlbum(0, 1); err != nil || p.Count != 3 {
		t.Fatal(err, p)
	}
	dst := filepath.Join(dir, p.Choices[0].Albums[0])
	if err := os.MkdirAll(dst, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dst, "notes.txt"), []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := p.ChooseAlbum(0, 0); err != nil || p.Count != 2 {
		t.Fatal(err, p)
	}
	if err := p.ChooseAlbum(0, 1); err != nil || p.Count != 3 {
		t.Fatal(err, p)
	}
	if r := p.Apply(); r.Moved != 3 || r.Error != "" {
		t.Fatal(r)
	}
	for i, want := range []string{"old", "new"} {
		b, err := os.ReadFile(filepath.Join(dir, p.Choices[0].Albums[i], "notes.txt"))
		if err != nil || string(b) != want {
			t.Fatal(err, string(b))
		}
	}
}

func TestCloudFilesCheckSelectedFolder(t *testing.T) {
	dir := t.TempDir()
	sampleTrack(t, filepath.Join(dir, "song.mp3"))
	if err := os.WriteFile(filepath.Join(dir, "booklet.pdf"), []byte("notes"), 0600); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "nested")
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	sampleTrack(t, filepath.Join(sub, "other.mp3"))
	old := availability
	t.Cleanup(func() { availability = old })
	availability = func(string, os.FileInfo) string { return local }
	c, err := ScanCatalog(dir)
	if err != nil {
		t.Fatal(err)
	}
	availability = func(string, os.FileInfo) string { return cloud }
	ids, err := c.CloudFiles([]int{0})
	if err != nil || len(ids) != 2 {
		t.Fatal(err, ids)
	}
	for _, id := range ids {
		if c.Library.Entries[id].Parent != 0 {
			t.Fatal("nested file included")
		}
	}
	calls := 0
	availability = func(string, os.FileInfo) string {
		calls++
		if calls == 1 {
			return cloud
		}
		return local
	}
	if state, err := c.Download(context.Background(), ids[0]); err != nil || state != local {
		t.Fatal(state, err)
	}
	if ids, err = c.CloudFiles([]int{0}); err != nil || len(ids) != 0 {
		t.Fatal(ids, err)
	}
}

func TestAlbumlessTrackAndCompanion(t *testing.T) {
	root := t.TempDir()
	from := filepath.Join(root, "Unsorted")
	if err := os.Mkdir(from, 0700); err != nil {
		t.Fatal(err)
	}
	frame := make([]byte, 417)
	copy(frame, "\xff\xfb\x90\x00")
	if err := os.WriteFile(filepath.Join(from, "Zyce - Spirits.mp3"), bytes.Repeat(frame, 10), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(from, "notes.txt"), []byte("notes"), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := ScanCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := c.ReviewTags([]int{1})
	if err != nil {
		t.Fatal(err)
	}
	if result := c.SaveTags(rows); result.Saved != 1 {
		t.Fatal(result)
	}
	again, err := c.ReviewTags([]int{1})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range again {
		if c.Library.Entries[r.ID].Audio && (r.Tags.AlbumArtist != "Zyce" || r.Tags.Album != "" || len(r.Suggestions) > 0) {
			t.Fatal(r)
		}
	}
	p, err := c.PlanFolders([]int{1})
	if err != nil || p.Count != 2 {
		t.Fatal(err, p)
	}
	if result := p.Apply(); result.Moved != 2 || result.Folder != filepath.Join("Zyce", "Unknown Album") || result.Error != "" {
		t.Fatal(result)
	}
	for _, name := range []string{"Zyce - Spirits.mp3", "notes.txt"} {
		if _, err := os.Stat(filepath.Join(root, "Zyce", "Unknown Album", name)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCollectionKeepsAlbumTogether(t *testing.T) {
	root := t.TempDir()
	sampleTrack(t, filepath.Join(root, "01.mp3"))
	sampleTrack(t, filepath.Join(root, "02.mp3"))
	if err := os.WriteFile(filepath.Join(root, "Cover.jpg"), []byte("cover"), 0600); err != nil {
		t.Fatal(err)
	}
	p := previewRoot(t, root)
	for i := range p.originals {
		item := &p.originals[i]
		if item.Companion {
			continue
		}
		tags := item.tags
		tags.AlbumArtist, tags.Album, tags.Year, tags.CatalogNumber = "Gorovich", "Vortex", "2019", ""
		if item.Source == "01.mp3" {
			tags.Artist, tags.Title, tags.TrackNumber = "Gorovich feat Yael Cibulski", "Venus", 1
		} else {
			tags.Artist, tags.Title, tags.TrackNumber = "Gorovich", "Lucid Dream", 2
		}
	}
	for _, folder := range []string{"", "trance"} {
		if err := p.Retarget(folder != "", folder, true, true); err != nil {
			t.Fatal(err)
		}
		dir := filepath.Join(folder, "Gorovich", "Vortex (2019)")
		if len(p.Choices) != 1 || p.Choices[0].Selected != dir || p.Count != 3 {
			t.Fatalf("expected one album including cover in %s, got %+v", dir, p.Choices)
		}
		for _, item := range p.Items {
			if filepath.Dir(item.Target) != dir {
				t.Fatal(item.Target)
			}
			if item.Source == "01.mp3" && filepath.Base(item.Target) != "01. Gorovich feat Yael Cibulski - Venus.mp3" {
				t.Fatal(item.Target)
			}
		}
	}
}
