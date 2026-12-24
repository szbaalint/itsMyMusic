package metadata

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"go.senan.xyz/taglib"
)

type waveChunk struct {
	id           string
	offset, size int64
}

// Offsets include the 8-byte chunk header, sizes exclude it and the padding.
func waveChunks(f *os.File) (chunks []waveChunk, end int64, err error) {
	var b [8]byte
	le := binary.LittleEndian
	if _, err = f.ReadAt(b[:], 0); err != nil {
		return nil, 0, err
	}
	end = int64(le.Uint32(b[4:])) + 8
	for pos := int64(12); pos+8 <= end; {
		if _, err = f.ReadAt(b[:], pos); err != nil {
			return nil, 0, err
		}
		c := waveChunk{string(b[:4]), pos, int64(le.Uint32(b[4:]))}
		if pos+8+c.size > end {
			return nil, 0, fmt.Errorf("Hiányos vagy sérült WAV-fájl.")
		}
		chunks = append(chunks, c)
		pos += 8 + c.size + c.size%2
	}
	return chunks, end, nil
}

func (c waveChunk) read(f *os.File) ([]byte, error) {
	if c.size > 32<<20 {
		return nil, fmt.Errorf("Nem támogatott WAV-címkeszerkezet.")
	}
	data := make([]byte, 8+c.size+c.size%2)
	// A missing final padding byte stays zero.
	_, err := f.ReadAt(data[:8+c.size], c.offset)
	return data, err
}

func appendChunk(out []byte, id string, data []byte) []byte {
	out = append(out, id...)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(data)))
	out = append(out, data...)
	if len(data)%2 != 0 {
		out = append(out, 0)
	}
	return out
}

// Windows-1252 differs from Latin-1 only in this range.
var windows1252 = []rune("€\u0081‚ƒ„…†‡ˆ‰Š‹Œ\u008dŽ\u008f\u0090‘’“”•–—˜™š›œ\u009džŸ")

// Many programs store INFO text in the Windows code page. TagLib expects UTF-8
// and aborts on anything else. Leave out binary data, such as NITR from DJ tools.
func infoText(data []byte) (text []byte, changed bool) {
	data = bytes.TrimRight(data, "\x00")
	if utf8.Valid(data) {
		return data, false
	}
	var out []rune
	for _, b := range data {
		switch {
		case b < 32 && b != '\t' && b != '\r' && b != '\n':
			return nil, true
		case b >= 0x80 && b < 0xa0:
			out = append(out, windows1252[b-0x80])
		default:
			out = append(out, rune(b))
		}
	}
	return []byte(string(out)), true
}

func readableInfo(info []byte) (out []byte, changed bool) {
	out = []byte("INFO")
	for fields := info[4:]; len(fields) >= 8; {
		size := int64(binary.LittleEndian.Uint32(fields[4:]))
		if size > int64(len(fields)-8) {
			break
		}
		id := string(fields[:4])
		text, fixed := infoText(fields[8 : 8+size])
		changed = changed || fixed || id == "NITR"
		if text != nil && id != "NITR" {
			out = appendChunk(out, id, append(text, 0))
		}
		fields = fields[min(8+size+size%2, int64(len(fields))):]
	}
	return out, changed
}

// Expose only readable text and ID3 to TagLib in a tiny WAV without audio.
// Keep the samples and the original LIST byte-for-byte, writing only ID3.
func waveInfo(path string, changes map[string][]string, check func() error) (map[string][]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if _, err = ParseWave(f); err != nil {
		return nil, err
	}
	invalid := fmt.Errorf("Nem támogatott WAV-címkeszerkezet.")
	chunks, end, err := waveChunks(f)
	if err != nil {
		return nil, err
	}
	var info, oldID3 []byte
	var old *waveChunk
	changed := false
	for i, c := range chunks {
		switch {
		case strings.EqualFold(c.id, "ID3 "):
			if old != nil {
				return nil, invalid
			}
			old = &chunks[i]
			if oldID3, err = c.read(f); err != nil {
				return nil, err
			}
			if !validID3Chunk(oldID3) {
				return nil, invalid
			}
		case c.id == "LIST" && c.size >= 4 && info == nil:
			data, err := c.read(f)
			if err != nil {
				return nil, err
			}
			if string(data[8:12]) == "INFO" {
				info, changed = readableInfo(data[8 : 8+c.size])
			}
		}
	}
	if !changed {
		// The INFO text is not what TagLib failed on.
		return nil, invalid
	}
	small := []byte("RIFF\x00\x00\x00\x00WAVE")
	small = appendChunk(small, "fmt ", []byte("\x01\x00\x01\x00\x44\xac\x00\x00\x88\x58\x01\x00\x02\x00\x10\x00"))
	small = appendChunk(small, "data", nil)
	small = append(small, oldID3...)
	small = appendChunk(small, "LIST", info)
	binary.LittleEndian.PutUint32(small[4:], uint32(len(small)-8))
	tmp, err := os.CreateTemp("", "itsMyMusic-*.wav")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(small)
	closeErr := tmp.Close()
	if err != nil {
		return nil, err
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if changes == nil {
		return taglib.ReadTags(tmp.Name())
	}
	if err = taglib.WriteTags(tmp.Name(), changes, 0); err != nil {
		return nil, err
	}
	id3, err := savedID3(tmp.Name())
	if err != nil {
		return nil, err
	}
	stat, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if stat.Size() != end || end%2 != 0 {
		return nil, invalid
	}
	off, retired := end, int64(0)
	if old != nil {
		if old.offset+int64(len(oldID3)) == end {
			off = old.offset
		} else {
			// Other data follows. Append the new tag and retire this one.
			retired, oldID3 = old.offset, nil
		}
	}
	if off+int64(len(id3))-8 > 1<<32-1 {
		return nil, invalid
	}
	if err = check(); err != nil {
		return nil, err
	}
	return nil, replaceWaveID3(path, off, id3, oldID3, retired)
}

func savedID3(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	chunks, _, err := waveChunks(f)
	if err != nil {
		return nil, err
	}
	for _, c := range chunks {
		if strings.EqualFold(c.id, "ID3 ") {
			data, err := c.read(f)
			if err == nil && !validID3Chunk(data) {
				break
			}
			return data, err
		}
	}
	return nil, fmt.Errorf("Nem támogatott WAV-címkeszerkezet.")
}

func replaceWaveID3(path string, off int64, id3, oldID3 []byte, retired int64) error {
	out, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer out.Close()
	replace := func(chunk []byte) error {
		if _, err := out.WriteAt(chunk, off); err != nil {
			return err
		}
		length := off + int64(len(chunk))
		if err := out.Truncate(length); err != nil {
			return err
		}
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], uint32(length-8))
		_, err := out.WriteAt(b[:], 4)
		return err
	}
	err = replace(id3)
	if err == nil && retired > 0 {
		_, err = out.WriteAt([]byte("JUNK"), retired)
	}
	if err != nil {
		if rollback := replace(oldID3); rollback != nil {
			return fmt.Errorf("%w (visszaállítás: %v)", err, rollback)
		}
	}
	return err
}

func validID3Chunk(b []byte) bool {
	if len(b) < 11 || !strings.EqualFold(string(b[:4]), "ID3 ") || string(b[8:11]) != "ID3" {
		return false
	}
	n := int(binary.LittleEndian.Uint32(b[4:]))
	return 8+n+n%2 == len(b)
}
