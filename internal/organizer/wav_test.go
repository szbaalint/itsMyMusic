package organizer

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"testing"

	"go.senan.xyz/taglib"
	"itsMyMusic/internal/metadata"
)

func TestWavePreview(t *testing.T) {
	le := binary.LittleEndian
	for _, tc := range []struct {
		name         string
		format, bits uint16
		src, want    []byte
	}{
		{"unsigned", 1, 8, []byte{0, 128, 255, 1}, []byte{0, 128, 0, 0, 0, 127, 0, 129}},
		{"pcm24", 1, 24, []byte{1, 2, 3, 4, 5, 6}, []byte{2, 3, 5, 6}},
		{"pcm32", 1, 32, []byte{1, 2, 3, 4, 5, 6, 7, 8}, []byte{3, 4, 7, 8}},
		{"float32", 3, 32, []byte{0, 0, 0, 63, 0, 0, 128, 191}, []byte{0, 64, 0, 128}},
		{"float64", 3, 64, []byte{0, 0, 0, 0, 0, 0, 240, 63}, []byte{255, 127}},
		{"compressed", 17, 16, []byte{0, 0}, nil},
		{"truncated", 1, 24, []byte{0, 0}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := waveFixture(tc.src)
			le.PutUint16(b[20:], tc.format)
			le.PutUint32(b[28:], 8000*uint32(tc.bits/8))
			le.PutUint16(b[32:], tc.bits/8)
			le.PutUint16(b[34:], tc.bits)
			// A metadata chunk with odd length and one padding byte.
			b = bytes.Join([][]byte{b[:36], []byte("JUNK\x01\x00\x00\x00x\x00"), b[36:]}, nil)
			le.PutUint32(b[4:], uint32(len(b)-8))
			f, err := os.CreateTemp(t.TempDir(), "*.wav")
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			if _, err = f.Write(b); err != nil {
				t.Fatal(err)
			}
			preview, size, err := newWavePreview(f)
			if tc.want == nil {
				if err == nil {
					t.Fatal("invalid samples accepted")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			want := waveFixture(tc.want)
			if size != int64(len(want)) {
				t.Fatal(size)
			}
			for off := 0; off < len(want); off++ {
				got, err := io.ReadAll(io.NewSectionReader(preview, int64(off), size-int64(off)))
				if err != nil || !bytes.Equal(got, want[off:]) {
					t.Fatalf("offset %d: %x %v", off, got, err)
				}
			}
		})
	}
}

func TestWaveReport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.wav")
	if err := os.WriteFile(path, waveFixture(make([]byte, 16000)), 0600); err != nil {
		t.Fatal(err)
	}
	if err := taglib.WriteTags(path, map[string][]string{"ARTIST": {"Előadó"}, "GENRE": {"Test"}, "BPM": {"137"}, "TRAKTOR4": {"omit"}}, 0); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := metadata.Inspect(f, path)
	if r.Warning != "" || r.Tags.Length != "0:01" || r.Tags.Artist != "Előadó" || r.Raw["BPM"] != "137" || r.Raw["TRAKTOR4"] != "" || r.Headers["Mintavétel"] != "8000 Hz" || r.Fields["Műfaj"] != "Test" {
		t.Fatal(r)
	}
}

func TestWaveINFO(t *testing.T) {
	b := append(waveFixture(make([]byte, 16)), []byte("LIST\x12\x00\x00\x00INFOIART\x06\x00\x00\x00Alice\x00")...)
	binary.LittleEndian.PutUint32(b[4:], uint32(len(b)-8))
	path := filepath.Join(t.TempDir(), "info.wav")
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	tags, err := metadata.Read(path)
	if err != nil || tags.Artist != "Alice" {
		t.Fatal(tags, err)
	}
}

func TestUntaggedPCMReview(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "01 - Artist - Title.wav")
	data := waveFixture(make([]byte, 44100*4))
	binary.LittleEndian.PutUint16(data[22:], 2)
	binary.LittleEndian.PutUint32(data[24:], 44100)
	binary.LittleEndian.PutUint32(data[28:], 44100*4)
	binary.LittleEndian.PutUint16(data[32:], 4)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	// The open handle alone suffices even if TagLib cannot reopen the path.
	tags, err := metadata.ReadFile(f, filepath.Join(root, "unavailable.wav"))
	f.Close()
	if err != nil || tags.Length != "0:01" {
		t.Fatal(tags, err)
	}
	c, err := ScanCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := c.ReviewTags([]int{0})
	if err != nil || len(rows) != 1 || rows[0].Warning != "" || len(rows[0].Suggestions) == 0 {
		t.Fatal(rows, err)
	}
}

func TestBinaryWaveInfo(t *testing.T) {
	dir := t.TempDir()
	stem := "Artist - Artist - Album - 04 Track"
	path := filepath.Join(dir, stem+".wav")
	chunk := func(name string, payload []byte) []byte {
		b := append([]byte(name), 0, 0, 0, 0)
		binary.LittleEndian.PutUint32(b[4:], uint32(len(payload)))
		b = append(b, payload...)
		if len(payload)%2 != 0 {
			b = append(b, 0)
		}
		return b
	}
	fields := append([]byte("INFO"), chunk("INAM", []byte(stem+"\x00"))...)
	fields = append(fields, chunk("NITR", []byte("NTKB\xff\xfe\xff\x00"))...)
	data := append(waveFixture(make([]byte, 128)), chunk("LIST", fields)...)
	binary.LittleEndian.PutUint32(data[4:], uint32(len(data)-8))
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	c, err := ScanCatalog(dir)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := c.ReviewTags([]int{0})
	if err != nil || len(rows) != 1 || rows[0].Warning != "" {
		t.Fatal(rows, err)
	}
	if result := c.SaveTags(rows); result.Saved != 1 {
		t.Fatal(result)
	}
	tags, err := metadata.Read(path)
	if err != nil || tags.Artist != "Artist" || tags.Title != "Track" || tags.Album != "Album" || tags.TrackNumber != 4 {
		t.Fatal(tags, err)
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Contains(after, data[44:]) {
		t.Fatal("lost original WAV data or INFO", err)
	}
}
