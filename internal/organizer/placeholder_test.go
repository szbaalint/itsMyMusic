package organizer

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"go.senan.xyz/taglib"
	"itsMyMusic/internal/metadata"
)

// Build the tags by hand, since TagLib does not write these values itself.
func taggedAudio(ext, field, value string) []byte {
	frame := make([]byte, 417)
	copy(frame, "\xff\xfb\x90\x00")
	audio := bytes.Repeat(frame, 12)
	if ext == ".mp3" {
		id := map[string]string{"TRACKNUMBER": "TRCK", "DATE": "TYER"}[field]
		body := append([]byte{3}, value...)
		tag := append([]byte(id), 0, 0, 0, byte(len(body)), 0, 0)
		tag = append(tag, body...)
		return append(append([]byte("ID3\x03\x00\x00\x00\x00\x00"), byte(len(tag))), append(tag, audio...)...)
	}
	le := binary.LittleEndian
	text := field + "=" + value
	comment := le.AppendUint32(le.AppendUint32(nil, 0), 1)
	comment = append(le.AppendUint32(comment, uint32(len(text))), text...)
	data := append([]byte("fLaC\x00\x00\x00\x22"), make([]byte, 34)...)
	data = append(data, 0x84, 0, 0, byte(len(comment)))
	return append(append(data, comment...), audio...)
}

func TestPlaceholderTagsDoNotBlockSaving(t *testing.T) {
	for _, ext := range []string{".mp3", ".flac"} {
		for _, tc := range []struct{ field, value, want string }{
			{"TRACKNUMBER", "A1", "A1"},
			{"TRACKNUMBER", "0", "1"},
			{"TRACKNUMBER", "0/12", "1/12"},
			{"TRACKNUMBER", "3", "3"},
			{"DATE", "0000", "2014"},
			{"DATE", "2009", "2009"},
		} {
			t.Run(ext+"_"+tc.field+"_"+filepath.Base(tc.value), func(t *testing.T) {
				root := t.TempDir()
				dir := filepath.Join(root, "Label Artist - Some Album (2014)")
				if err := os.Mkdir(dir, 0700); err != nil {
					t.Fatal(err)
				}
				file := filepath.Join(dir, "01. Singer - Song"+ext)
				if err := os.WriteFile(file, taggedAudio(ext, tc.field, tc.value), 0600); err != nil {
					t.Fatal(err)
				}
				if before, err := taglib.ReadTags(file); err != nil || len(before[tc.field]) != 1 || before[tc.field][0] != tc.value {
					t.Fatal("bad fixture", before, err)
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
				after, err := taglib.ReadTags(file)
				if err != nil || after["TITLE"][0] != "Song" || after["ALBUM"][0] != "Some Album" || after[tc.field][0] != tc.want {
					t.Fatal(after, err)
				}
			})
		}
	}
}

// Without a number in the filename, an existing value is not part of the changes.
func TestSavingOtherTagsKeepsTrack(t *testing.T) {
	for _, ext := range []string{".mp3", ".flac"} {
		for _, value := range []string{"A1", "0", "3/12", "1-2", "B12", "Á1"} {
			root := t.TempDir()
			dir := filepath.Join(root, "Music")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(dir, "Singer - Song"+ext)
			data := taggedAudio(ext, "TRACKNUMBER", value)
			if err := os.WriteFile(file, data, 0600); err != nil {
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
				t.Fatal(ext, value, result)
			}
			after, err := taglib.ReadTags(file)
			if err != nil || after["TITLE"][0] != "Song" || (value != "0" && (len(after["TRACKNUMBER"]) != 1 || after["TRACKNUMBER"][0] != value)) {
				t.Fatal(ext, value, after, err)
			}
			saved, err := os.ReadFile(file)
			if err != nil || !bytes.HasSuffix(bytes.TrimSuffix(saved, id3v1(saved)), data[len(data)-12*417:]) {
				t.Fatal("audio changed", ext, value, err)
			}
		}
	}
}

func id3v1(data []byte) []byte {
	if i := len(data) - 128; i >= 0 && bytes.HasPrefix(data[i:], []byte("TAG")) {
		return data[i:]
	}
	return nil
}

func TestSavingOtherTagsKeepsTextDate(t *testing.T) {
	file := filepath.Join(t.TempDir(), "x.mp3")
	for _, date := range []string{"c2005", "unknown", "0000", "2005-05"} {
		if err := os.WriteFile(file, taggedAudio(".mp3", "DATE", date), 0600); err != nil {
			t.Fatal(err)
		}
		if err := metadata.WriteSuggestions(file, map[string]metadata.Suggestion{"Title": {Value: "Song"}}, func() error { return nil }); err != nil {
			t.Fatal(date, err)
		}
		after, err := taglib.ReadTags(file)
		if err != nil || after["TITLE"][0] != "Song" || (date != "0000" && (len(after["DATE"]) != 1 || after["DATE"][0] != date)) {
			t.Fatal(date, after, err)
		}
	}
}

// A corrected title must not depend on the artist staying as it was.
func TestEditedArtistKeepsTitleCorrection(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "9B0 - Bulb.mp3")
	if err := os.WriteFile(file, taggedAudio(".mp3", "TRACKNUMBER", "3"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := taglib.WriteTags(file, map[string][]string{"TITLE": {"9B0 - Bulb"}}, 0); err != nil {
		t.Fatal(err)
	}
	c, err := ScanCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := c.ReviewTags([]int{0})
	if err != nil || rows[0].Suggestions["Title"].Value != "Bulb" {
		t.Fatal(rows, err)
	}
	batch := TagBatch{Rows: rows}
	if _, err = batch.Edit(rows[0].ID, "Artist", "Someone"); err != nil {
		t.Fatal(err)
	}
	if result := c.SaveTags(rows); result.Saved != 1 {
		t.Fatal(result)
	}
	if after, err := taglib.ReadTags(file); err != nil || after["TITLE"][0] != "Bulb" || after["ARTIST"][0] != "Someone" {
		t.Fatal(after, err)
	}
}

// WAV has no safe place to restore the value, so nothing may be written.
func TestUnpreservableTrackLeavesFileUntouched(t *testing.T) {
	file := filepath.Join(t.TempDir(), "x.wav")
	if err := os.WriteFile(file, waveFixture(make([]byte, 16000)), 0600); err != nil {
		t.Fatal(err)
	}
	if err := taglib.WriteTags(file, map[string][]string{"TRACKNUMBER": {"7"}, "ARTIST": {"Singer"}}, 0); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	// Change the text without changing any chunk or frame size.
	i := bytes.Index(data, []byte("TRCK"))
	if i < 0 || data[i+11] != '7' {
		t.Fatal("bad fixture")
	}
	data[i+11] = 'A'
	if err = os.WriteFile(file, data, 0600); err != nil {
		t.Fatal(err)
	}
	nochange := func() error { return nil }
	if err = metadata.WriteSuggestions(file, map[string]metadata.Suggestion{"Title": {Value: "Song"}}, nochange); err == nil {
		t.Fatal("saved")
	}
	if now, err := os.ReadFile(file); err != nil || !bytes.Equal(now, data) {
		t.Fatal("file changed", err)
	}
}

func TestFolderNamesDropTrailingDots(t *testing.T) {
	for _, tc := range []struct {
		tags metadata.Tags
		want string
	}{
		{metadata.Tags{Artist: "Fred again..", Title: "Song", Album: "Vol. "}, filepath.Join("Fred again", "Vol", "Fred again.. - Song.mp3")},
		{metadata.Tags{Artist: "The Notorious B.I.G.", Title: "Song", Album: "Life.", Year: "1997"}, filepath.Join("The Notorious B.I.G", "Life. (1997)", "The Notorious B.I.G. - Song.mp3")},
	} {
		if got, reason := targetName(tc.tags, ".mp3"); reason != "" || got != tc.want {
			t.Errorf("got %q (%s), want %q", got, reason, tc.want)
		}
	}
	if got, reason := targetName(metadata.Tags{Artist: "...", Title: "Song"}, ".mp3"); reason == "" {
		t.Error("accepted a folder without a name", got)
	}
}
