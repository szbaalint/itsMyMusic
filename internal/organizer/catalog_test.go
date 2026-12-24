package organizer

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"itsMyMusic/internal/metadata"
)

func TestDesktopCatalog(t *testing.T) {
	dir := t.TempDir()
	album := filepath.Join(dir, "Élő")
	if err := os.Mkdir(album, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(album, "A.mp3"), []byte("ID3\x03\x00\x00\x00\x00\x00\x12TLEN\x00\x00\x00\x08\x00\x00\x00245000\x00"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "info.txt"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	c, err := ScanCatalog(dir)
	if err != nil {
		t.Fatal(err)
	}
	rows := c.Library.Entries
	if len(rows) != 4 || rows[0].Parent != -1 || rows[1].Name != "Élő" || rows[2].Folder != album || rows[2].Parent != 1 || !rows[2].Audio || rows[2].Ext != "mp3" || rows[3].Audio {
		t.Fatal(rows)
	}
	for _, id := range []int{-1, 0, 1, 3, 4} {
		if _, err := c.Details(context.Background(), id, false); err == nil {
			t.Fatalf("invalid track %d accepted", id)
		}
	}
	tags, err := c.Details(context.Background(), 2, false)
	if err != nil || tags.Tags.Length != "4:05" {
		t.Fatal(tags, err)
	}
}

func TestLocalDetailsRechecksAvailability(t *testing.T) {
	oldProbe, oldReader := availability, readResident
	t.Cleanup(func() { availability, readResident = oldProbe, oldReader })
	dir := t.TempDir()
	path := filepath.Join(dir, "track.mp3")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	state := local
	availability = func(p string, info os.FileInfo) string {
		if p != path {
			t.Fatal(p)
		}
		return state
	}
	reads := 0
	readResident = func(p string) (metadata.Tags, error) {
		reads++
		return metadata.Tags{Artist: "Test"}, nil
	}
	c, err := ScanCatalog(dir)
	if err != nil {
		t.Fatal(err)
	}
	if reads != 0 || c.Library.Entries[1].Folder != dir || c.Library.Entries[1].Availability != local {
		t.Fatal(c.Library)
	}
	for _, s := range []string{cloud, unknown, local} {
		state = s
		d, err := c.Details(context.Background(), 1, true)
		if err != nil || d.Availability != s {
			t.Fatal(d, err)
		}
		if s == local {
			if reads != 1 || d.Tags == nil || d.Tags.Artist != "Test" {
				t.Fatal(d)
			}
		} else if reads != 0 || d.Tags != nil {
			t.Fatal("non-local track opened")
		}
	}
}
