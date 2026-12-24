package metadata

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"go.senan.xyz/taglib"
)

// ID3 frames whose text TagLib discards on every save unless it starts with a
// positive number. "A1" and "c2005" are lost, "01/12" and "1-2" are not.
var numberedFrames = map[string]string{taglib.TrackNumber: "TRCK", taglib.Date: "TDRC"}
var survivesSave = regexp.MustCompile(`^\s*0*[1-9]`)

// Return the values to put back after saving, or refuse before writing if the
// container does not allow it.
func fragileFrames(path string, before, changes map[string][]string) (map[string]string, error) {
	frames := map[string]string{}
	for key := range numberedFrames {
		values := before[key]
		if _, changed := changes[key]; changed || placeholders(key, values) {
			continue
		}
		lost := false
		for _, v := range values {
			lost = lost || !survivesSave.MatchString(v)
		}
		if !lost {
			continue
		}
		switch strings.ToLower(filepath.Ext(path)) {
		case ".mp3", ".mp2":
			if len(values) == 1 && len(values[0]) < 100 {
				frames[key] = values[0]
				continue
			}
		case ".wav", ".aac", ".dsf":
		default:
			continue
		}
		return nil, fmt.Errorf("A(z) %s mező értéke nem őrizhető meg ennél a fájlnál. Előbb írd át: %s", key, strings.Join(values, ", "))
	}
	return frames, nil
}

// TagLib keeps digits, so let it reserve a frame of exactly the same length.
func reservedValue(value string) string { return strings.Repeat("1", len(value)) }

// Put the original text over the reserved digits. Nothing else moves.
func restoreFrame(path, id, value string) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	invalid := fmt.Errorf("Nem sikerült visszaolvasni: %s", id)
	var h [10]byte
	if _, err = f.ReadAt(h[:], 0); err != nil {
		return err
	}
	if string(h[:3]) != "ID3" || h[3] != 4 || h[5] != 0 {
		return invalid
	}
	syncsafe := func(b []byte) int64 {
		return int64(b[0]&127)<<21 | int64(b[1]&127)<<14 | int64(b[2]&127)<<7 | int64(b[3]&127)
	}
	end := 10 + syncsafe(h[6:])
	for pos := int64(10); pos+10 <= end; {
		if _, err = f.ReadAt(h[:], pos); err != nil {
			return err
		}
		size := syncsafe(h[4:])
		if h[0] == 0 || pos+10+size > end {
			break
		}
		if string(h[:4]) == id {
			text := make([]byte, size)
			if _, err = f.ReadAt(text, pos+10); err != nil {
				return err
			}
			if string(text[min(1, len(text)):]) != reservedValue(value) {
				return invalid
			}
			// Text encoding 3 is UTF-8.
			_, err = f.WriteAt(append([]byte{3}, value...), pos+10)
			return err
		}
		pos += 10 + size
	}
	return invalid
}
