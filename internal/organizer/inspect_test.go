package organizer

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestInspectCloudMP3(t *testing.T) {
	old := availability
	t.Cleanup(func() { availability = old })
	state := cloud
	availability = func(string, os.FileInfo) string { return state }
	dir := t.TempDir()
	path := filepath.Join(dir, "track.mp3")
	data := []byte("ID3\x03\x00\x00\x00\x00\x00\x10TIT2\x00\x00\x00\x06\x00\x00\x00Misty")
	data = append(data, 0xff, 0xfb, 0x90, 0x00)
	data = append(data, make([]byte, 500)...)
	copy(data[len(data)-128:], "TAGOld")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	c, err := ScanCatalog(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []int{-1, 0, 2} {
		if _, err = c.Inspect(id); err == nil {
			t.Fatalf("invalid id %d", id)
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
	info, err := c.Inspect(1)
	if err != nil || info.Report == nil || info.Path != path || info.Size != int64(len(data)) || info.Availability != local {
		t.Fatal(info, err)
	}
	r := info.Report
	if r.Tags.Title != "Misty" || r.Raw["TIT2"] != "Misty" || r.Raw["ID3v1 · title"] != "Old" || r.Headers["Mintavétel"] != "44100 Hz" || r.Headers["Első keret bitrátája"] != "128 kb/s" {
		t.Fatalf("%+v", r)
	}
}

func TestInspectFLAC(t *testing.T) {
	dir := t.TempDir()
	data := make([]byte, 42)
	copy(data, "fLaC\x80\x00\x00\x22")
	binary.BigEndian.PutUint64(data[18:], uint64(48000)<<44|1<<41|23<<36|96000)
	if err := os.WriteFile(filepath.Join(dir, "song.flac"), data, 0600); err != nil {
		t.Fatal(err)
	}
	c, err := ScanCatalog(dir)
	if err != nil {
		t.Fatal(err)
	}
	info, err := c.Inspect(1)
	if err != nil || info.Report == nil {
		t.Fatal(err)
	}
	h := info.Report.Headers
	if h["Csatornák"] != "2" || h["Bitmélység"] != "24 bit" || h["Mintavétel"] != "48000 Hz" || info.Report.Tags.Length != "0:02" {
		t.Fatal(info.Report)
	}
}
