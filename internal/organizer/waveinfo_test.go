package organizer

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"itsMyMusic/internal/metadata"
)

func riffChunk(name string, payload []byte) []byte {
	b := binary.LittleEndian.AppendUint32([]byte(name), uint32(len(payload)))
	b = append(b, payload...)
	if len(payload)%2 != 0 {
		b = append(b, 0)
	}
	return b
}

func riffFile(parts ...[]byte) []byte {
	b := append([]byte("RIFF\x00\x00\x00\x00WAVE"), bytes.Join(parts, nil)...)
	binary.LittleEndian.PutUint32(b[4:], uint32(len(b)-8))
	return b
}

// TagLib aborts on INFO text that is not UTF-8, wherever the chunk is.
func TestLegacyEncodedWaveInfo(t *testing.T) {
	format := waveFixture(make([]byte, 128))[12:36]
	extended := riffChunk("fmt ", append(bytes.Clone(format[8:]), 0, 0))
	data := riffChunk("data", bytes.Repeat([]byte{1, 2, 3, 4}, 32))
	info := riffChunk("LIST", bytes.Join([][]byte{[]byte("INFO"),
		riffChunk("INAM", []byte("Caf\xe9 \x96 Live\x00")),
		riffChunk("ICOP", []byte("\xa9 2020")),
		riffChunk("ISFT", []byte("\xff\xfe\x00\x01")),
	}, nil))
	cue := riffChunk("cue ", make([]byte, 4))
	for name, file := range map[string][]byte{
		"tags last":    riffFile(format, data, info),
		"tags first":   riffFile(info, format, data),
		"extra chunks": riffFile(cue, extended, data, info, cue),
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "x.wav")
			if err := os.WriteFile(path, file, 0600); err != nil {
				t.Fatal(err)
			}
			tags, err := metadata.Read(path)
			if err != nil || tags.Title != "Café – Live" {
				t.Fatal(tags, err)
			}
			save := func(field, value string) {
				t.Helper()
				if err := metadata.WriteSuggestions(path, map[string]metadata.Suggestion{field: {Value: value}}, func() error { return nil }); err != nil {
					t.Fatal(err)
				}
			}
			save("Artist", "Singer")
			now, err := os.ReadFile(path)
			if err != nil || !bytes.HasPrefix(now[8:], file[8:]) {
				t.Fatal("changed existing chunks", err)
			}
			save("Album", "Album")

			// Another program may add data after our tag.
			now, err = os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(path, riffFile(now[12:], cue), 0600); err != nil {
				t.Fatal(err)
			}
			save("CatalogNumber", "ABC1")
			tags, err = metadata.Read(path)
			if err != nil || tags.Title != "Café – Live" || tags.Artist != "Singer" || tags.Album != "Album" || tags.CatalogNumber != "ABC1" {
				t.Fatal(tags, err)
			}
			if now, err = os.ReadFile(path); err != nil || !bytes.HasPrefix(now[8:], file[8:]) || int(binary.LittleEndian.Uint32(now[4:])) != len(now)-8 {
				t.Fatal("damaged file", err)
			}
		})
	}
}
