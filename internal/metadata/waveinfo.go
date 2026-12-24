package metadata

import (
	"encoding/binary"
	"fmt"
	"os"
	"strings"

	"go.senan.xyz/taglib"
)

// Some DJ tools store binary NITR data among LIST/INFO text fields.
// Expose only text and ID3 to TagLib in a tiny WAV without audio. Keep the
// original LIST (including NITR) byte-for-byte, writing only a trailing ID3.
func waveInfo(path string, changes map[string][]string, check func() error) (map[string][]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	w, err := ParseWave(f)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	end := w.Offset + w.Size + w.Size%2
	invalid := fmt.Errorf("Nem támogatott WAV-címkeszerkezet.")
	if w.Offset != 44 || info.Size()-end < 12 || info.Size()-end > 32<<20 {
		return nil, invalid
	}
	le := binary.LittleEndian
	header := make([]byte, 44)
	if _, err = f.ReadAt(header, 0); err != nil {
		return nil, err
	}
	if int64(le.Uint32(header[4:]))+8 != info.Size() {
		return nil, invalid
	}
	tail := make([]byte, info.Size()-end)
	if _, err = f.ReadAt(tail, end); err != nil {
		return nil, err
	}
	n := int(le.Uint32(tail[4:])) + 8
	if string(tail[:4]) != "LIST" || string(tail[8:12]) != "INFO" || n < 12 || n > len(tail) || n%2 != 0 {
		return nil, invalid
	}
	oldID3 := tail[n:]
	if len(oldID3) > 0 && !validID3Chunk(oldID3) {
		return nil, invalid
	}
	text := append([]byte(nil), tail[:12]...)
	for fields := tail[12:n]; len(fields) > 0; {
		if len(fields) < 8 {
			return nil, invalid
		}
		size := int(le.Uint32(fields[4:]))
		next := 8 + size + size%2
		if next > len(fields) {
			return nil, invalid
		}
		if string(fields[:4]) != "NITR" {
			text = append(text, fields[:next]...)
		}
		fields = fields[next:]
	}
	if len(text) == n {
		return nil, invalid
	}
	le.PutUint32(text[4:], uint32(len(text)-8))
	le.PutUint32(header[40:], 0)
	le.PutUint32(header[4:], uint32(36+len(text)+len(oldID3)))
	tmp, err := os.CreateTemp("", "itsMyMusic-*.wav")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(append(append(header, oldID3...), text...))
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
	data, err := os.ReadFile(tmp.Name())
	if err != nil {
		return nil, err
	}
	if len(data) < 52 {
		return nil, invalid
	}
	size := int(le.Uint32(data[48:]))
	stop := 52 + size + size%2
	if stop > len(data) || !validID3Chunk(data[44:stop]) {
		return nil, invalid
	}
	id3 := data[44:stop]
	off := end + int64(n)
	if off+int64(len(id3))-8 > 1<<32-1 {
		return nil, invalid
	}
	if err = check(); err != nil {
		return nil, err
	}
	return nil, replaceWaveID3(path, off, id3, oldID3)
}

func replaceWaveID3(path string, off int64, id3, oldID3 []byte) error {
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
	if err = replace(id3); err != nil {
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
