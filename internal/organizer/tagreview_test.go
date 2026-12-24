package organizer

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestReviewTags(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "Artist - Release (2024) [CAT01]")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	sampleTrack(t, filepath.Join(root, "not selected.mp3"))
	file := filepath.Join(dir, "01. Different - Name.mp3")
	original := sampleTrack(t, file)
	if err := os.WriteFile(filepath.Join(dir, "cover.jpg"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Singer - Song.mp3"), make([]byte, 256), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := ScanCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := c.ReviewTags([]int{1})
	if err != nil || len(rows) != 3 {
		t.Fatal(err, rows)
	}
	if rows[0].Tags.Title != "Title" || len(rows[0].Suggestions) != 0 {
		t.Fatal(rows[0])
	}
	if rows[1].Warning == "" || len(rows[1].Suggestions) != 0 {
		t.Fatal(rows[1])
	}
	if rows[2].Suggestions["Artist"].Value != "Singer" || rows[2].Suggestions["Album"].Value != "Release" || rows[2].Suggestions["CatalogNumber"].Value != "CAT01" {
		t.Fatal(rows[2])
	}
	if data, err := os.ReadFile(file); err != nil || !bytes.Equal(original, data) {
		t.Fatal("file changed")
	}
}

func TestResetTagColumn(t *testing.T) {
	root := t.TempDir()
	for _, file := range []string{"01. Artist - Title.mp3", "02. Other - Song.mp3"} {
		if err := os.WriteFile(filepath.Join(root, file), make([]byte, 256), 0600); err != nil {
			t.Fatal(err)
		}
	}
	c, err := ScanCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := c.ReviewTags([]int{0})
	if err != nil || len(rows) != 2 {
		t.Fatal(rows, err)
	}
	batch := TagBatch{Rows: rows}
	if _, err = batch.Edit(1, "Artist", "Custom"); err != nil {
		t.Fatal(err)
	}
	batch.ResetColumn("Artist")
	for _, row := range rows {
		if _, ok := row.Suggestions["Artist"]; ok || row.Suggestions["Title"].Value == "" {
			t.Fatal(row)
		}
	}
}

func TestNameFallbackWhenTagsUnreadable(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "Artist - Release (2024)")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, ext := range []string{".wav", ".flac"} {
		if err := os.WriteFile(filepath.Join(dir, "02. Singer - Song"+ext), []byte("bad"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	c, err := ScanCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := c.ReviewTags([]int{1})
	if err != nil || len(rows) != 2 {
		t.Fatal(rows, err)
	}
	for _, row := range rows {
		if row.Warning != "" || !row.NameFallback || row.Suggestions["Artist"].Value != "Singer" || row.Suggestions["Album"].Value != "Release" || row.Suggestions["Title"].Value != "Song" {
			t.Fatal(row)
		}
	}
	result := c.SaveTags(rows)
	if result.Saved != 0 || len(result.Failures) != 2 {
		t.Fatal(result)
	}
	for _, row := range rows {
		if b, err := os.ReadFile(c.paths[row.ID]); err != nil || string(b) != "bad" {
			t.Fatal(err, string(b))
		}
	}
}
