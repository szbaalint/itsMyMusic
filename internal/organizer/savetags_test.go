package organizer

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"go.senan.xyz/taglib"
)

func TestSaveReviewedTags(t *testing.T) {
	for _, ext := range []string{".mp3", ".flac", ".WAV"} {
		t.Run(ext, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, "(2009) Super8 & Tab - Irufushi (Anjunabeats [ANJ139D])")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(dir, "02. Super8 & Tab - Irufushi [10A]"+ext)
			frame := make([]byte, 417)
			copy(frame, "\xff\xfb\x90\x00")
			audio := bytes.Repeat(frame, 12)
			data := audio
			if ext == ".WAV" {
				data = waveFixture(audio)
			}
			if ext == ".flac" {
				data = append([]byte("fLaC\x80\x00\x00\x22"), make([]byte, 34)...)
				data = append(data, audio...)
			}
			if err := os.WriteFile(file, data, 0600); err != nil {
				t.Fatal(err)
			}
			if err := taglib.WriteTags(file, map[string][]string{"TITLE": {"Super8 & Tab - Original"}, "GENRE": {"Trance"}, "BPM": {"137"}}, 0); err != nil {
				t.Fatal(err)
			}
			c, err := ScanCatalog(root)
			if err != nil {
				t.Fatal(err)
			}
			rows, err := c.ReviewTags([]int{1})
			if err != nil || len(rows) != 1 || rows[0].Warning != "" {
				t.Fatal(rows, err)
			}
			if rows[0].Tags.BPM != "137" {
				t.Fatal(rows[0].Tags)
			}
			// Skipping the review must plan from the original tags, not suggestions.
			skipped, err := c.PlanFolders([]int{1})
			if err != nil || skipped.Count != 0 {
				t.Fatal(skipped, err)
			}
			if unchanged, err := taglib.ReadTags(file); err != nil || len(unchanged["ALBUM"]) != 0 {
				t.Fatal(unchanged, err)
			}
			if result := c.SaveTags(rows); result.Saved != 1 {
				t.Fatal(result)
			}
			// The same catalog and selection must see the newly written tags.
			planned, err := c.PlanFolders([]int{1})
			target := filepath.Join("Super8 & Tab", "[ANJ139D] Irufushi (2009)", "[10A] [137BPM] 02. Super8 & Tab - Original"+ext)
			if err != nil || planned.Count != 1 || planned.Items[0].Target != target {
				t.Fatal(planned, err)
			}
			if _, err := os.Stat(filepath.Join(root, "Super8 & Tab")); !os.IsNotExist(err) {
				t.Fatal("preview created destination")
			}
			got, err := taglib.ReadTags(file)
			if err != nil {
				t.Fatal(err)
			}
			for key, want := range map[string]string{"BPM": "137", "INITIALKEY": "10A", "TITLE": "Original", "GENRE": "Trance", "ALBUM": "Irufushi", "CATALOGNUMBER": "ANJ139D", "DATE": "2009", "TRACKNUMBER": "2", "ARTIST": "Super8 & Tab", "ALBUMARTIST": "Super8 & Tab"} {
				if len(got[key]) != 1 || got[key][0] != want {
					t.Fatalf("%s: %+v", key, got)
				}
			}
			content, err := os.ReadFile(file)
			if err != nil || !bytes.Contains(content, audio) {
				t.Fatal("audio changed", err)
			}
			details, err := c.Details(context.Background(), rows[0].ID, false)
			if err != nil || details.Tags == nil || details.Tags.InitialKey != "10A" || details.Tags.BPM != "137" {
				t.Fatal("missing key in catalog", details, err)
			}
			again, err := c.ReviewTags([]int{1})
			if err != nil || len(again[0].Suggestions) != 0 {
				t.Fatal(again, err)
			}
		})
	}
}

func TestSaveSkipsChangedFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "Artist - Title.mp3")
	frame := make([]byte, 417)
	copy(frame, "\xff\xfb\x90\x00")
	if err := os.WriteFile(file, bytes.Repeat(frame, 10), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := ScanCatalog(dir)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := c.ReviewTags([]int{0})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(file, []byte("external change"), 0600); err != nil {
		t.Fatal(err)
	}
	result := c.SaveTags(rows)
	if result.Saved != 0 || len(result.Failures) != 1 {
		t.Fatal(result)
	}
	if b, err := os.ReadFile(file); err != nil || string(b) != "external change" {
		t.Fatal(err)
	}
}

func TestSaveBatchProgress(t *testing.T) {
	dir := t.TempDir()
	frame := make([]byte, 417)
	copy(frame, "\xff\xfb\x90\x00")
	data := bytes.Repeat(frame, 10)
	for i := 1; i <= 122; i++ {
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%03d. Artist - Song.mp3", i)), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	c, err := ScanCatalog(dir)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := c.ReviewTags([]int{0})
	if err != nil || len(rows) != 122 {
		t.Fatal(len(rows), err)
	}
	if err := os.WriteFile(c.paths[rows[5].ID], []byte("external change"), 0600); err != nil {
		t.Fatal(err)
	}
	rows = append(rows, TagReview{Warning: "skip"}, TagReview{})
	next := 0
	result := c.SaveTagsWithProgress(rows, func(done, total int) {
		if done != next || total != 122 {
			t.Errorf("progress %d/%d, expected %d/122", done, total, next)
		}
		next++
	})
	if next != 123 || result.Saved != 121 || len(result.Failures) != 1 {
		t.Fatal(next, result)
	}
}

func TestManualEditsInPlace(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "01. Artist - Title.mp3")
	frame := make([]byte, 417)
	copy(frame, "\xff\xfb\x90\x00")
	audio := bytes.Repeat(frame, 12)
	if err := os.WriteFile(file, audio, 0600); err != nil {
		t.Fatal(err)
	}
	if err := taglib.WriteTags(file, map[string][]string{"TITLE": {"Old"}, "GENRE": {"Jazz"}, "TRACKNUMBER": {"1/12"}}, 0); err != nil {
		t.Fatal(err)
	}
	c, err := ScanCatalog(dir)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := c.ReviewTags([]int{0})
	if err != nil || len(rows) != 1 {
		t.Fatal(err, rows)
	}
	batch := TagBatch{Rows: rows}
	id := rows[0].ID
	if _, err := batch.Edit(id+1, "Title", "Bad"); err == nil {
		t.Fatal("unreviewed ID")
	}
	for field, value := range map[string]string{"Length": "2:00", "TrackNumber": "0", "Year": "202", "Title": "bad\nvalue"} {
		if _, err := batch.Edit(id, field, value); err == nil {
			t.Fatal(field)
		}
	}
	for field, value := range map[string]string{"Title": "Új cím", "TrackNumber": "02", "Artist": "Előadó", "AlbumArtist": "DJ", "Year": "2009", "Album": "Mix", "CatalogNumber": "ABC123"} {
		if _, err := batch.Edit(id, field, value); err != nil {
			t.Fatal(err)
		}
	}
	row, err := batch.Edit(id, "Title", "Old")
	if err != nil || row.Suggestions["Title"].Value != "" {
		t.Fatal(row, err)
	}
	if _, err = batch.Edit(id, "Title", "Új cím"); err != nil {
		t.Fatal(err)
	}
	before, err := taglib.ReadTags(file)
	if err != nil || before["TITLE"][0] != "Old" {
		t.Fatal(before, err)
	}
	if result := c.SaveTags(batch.Rows); result.Saved != 1 {
		t.Fatal(result)
	}
	info, err := os.Stat(file)
	if err != nil || !os.SameFile(info, row.original) {
		t.Fatal("file replaced", err)
	}
	after, err := taglib.ReadTags(file)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{"TITLE": "Új cím", "ARTIST": "Előadó", "TRACKNUMBER": "2/12", "GENRE": "Jazz", "ALBUMARTIST": "DJ", "DATE": "2009", "ALBUM": "Mix", "CATALOGNUMBER": "ABC123"} {
		if len(after[key]) == 0 || after[key][0] != want {
			t.Fatal(key, after)
		}
	}
	content, err := os.ReadFile(file)
	if err != nil || !bytes.Contains(content, audio) {
		t.Fatal("audio changed", err)
	}
}
