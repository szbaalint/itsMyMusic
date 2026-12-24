package organizer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"itsMyMusic/internal/metadata"
)

func TestMusic(t *testing.T) {
	dir := t.TempDir()
	// Small ID3v2.4 frames with UTF-8 text and single-byte syncsafe sizes.
	frames := ""
	for _, field := range []string{"TPE1Björk", "TIT2Track", "TALBAlbum1", "TLEN245000", "TDRL2020-05", "TDRC2019"} {
		frames += field[:4] + "\x00\x00\x00" + string(rune(len(field)-3)) + "\x00\x00\x03" + field[4:]
	}
	data := "ID3\x04\x00\x00\x00\x00\x00" + string(rune(len(frames))) + frames
	if err := os.WriteFile(filepath.Join(dir, "song.MP3"), []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "other.mp3"), []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	root, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	track := root.children[1]
	keys := []string{"open", "music", "music", "down", "open", "loadTags", "exit"}
	browse(root, func() (int, int) { return 80, 12 }, func(s string) {}, func() string {
		if len(keys) > 1 && track.music != (metadata.Tags{}) {
			t.Fatal("automatic metadata read")
		}
		k := keys[0]
		keys = keys[1:]
		return k
	})
	if root.children[0].music != (metadata.Tags{}) {
		t.Fatal("unselected track loaded")
	}
	if track.music != (metadata.Tags{Artist: "Björk", Title: "Track", Album: "Album1", Length: "4:05", Year: "2020"}) {
		t.Fatal(track.music)
	}
	for _, width := range []int{60, 80, 130, 170} {
		c := browserColumns(width, true)
		line, _ := c.row(track)
		for _, value := range []string{"Björk", "Track", "Album1", "4:05", "2020"} {
			if !strings.Contains(line, value) {
				t.Fatal(line)
			}
		}
		if utf8.RuneCountInString(line) > width-3 || utf8.RuneCountInString(c.header()) > width-1 {
			t.Fatal(c.header(), line)
		}
	}
}

func TestFolderTags(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "album"), 0700); err != nil {
		t.Fatal(err)
	}
	// ID3v2.2 and v2.3, without audio frames.
	old := "ID3\x02\x00\x00\x00\x00\x00\x0dTLE\x00\x00\x07\x00123000"
	modern := "ID3\x03\x00\x00\x00\x00\x00\x12TLEN\x00\x00\x00\x08\x00\x00\x00245000\x00"
	for name, data := range map[string]string{"a.mp3": old, "b.MP3": modern, "skip.txt": old, "album/song.mp3": modern, "bad.mp3": "bad"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	root, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	keys := []string{"files", "loadFolderTags", "exit"}
	var frame string
	browse(root, func() (int, int) { return 100, 15 }, func(s string) { frame = s }, func() string { k := keys[0]; keys = keys[1:]; return k })
	for _, want := range []string{"3 fájl", "Játékidővel: 2", "Hiba: 1", "2:03", "4:05"} {
		if !strings.Contains(frame, want) {
			t.Fatal(frame)
		}
	}
	if root.children[0].children[0].music.Length != "" || root.children[4].music.Length != "" {
		t.Fatal("unexpected file loaded")
	}
}
