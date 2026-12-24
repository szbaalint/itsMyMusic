package metadata

import (
	"encoding/binary"
	"fmt"
	"os"
	"strings"
)

// Wave describes the on-disk samples. RIFF chunk lengths exclude padding.
type Wave struct {
	plainPCM                      bool
	Format, Channels, Bits, Align uint16
	Rate                          uint32
	Offset, Size                  int64
}

func ParseWave(f *os.File) (Wave, error) {
	var w Wave
	bad := fmt.Errorf("Hiányos vagy sérült WAV-fájl.")
	info, err := f.Stat()
	if err != nil {
		return w, err
	}
	var b [40]byte
	le := binary.LittleEndian
	if _, err = f.ReadAt(b[:12], 0); err != nil || string(b[:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return w, bad
	}
	end := int64(le.Uint32(b[4:])) + 8
	if end > info.Size() {
		return w, bad
	}
	for pos := int64(12); pos+8 <= end; {
		if _, err = f.ReadAt(b[:8], pos); err != nil {
			return w, err
		}
		n := int64(le.Uint32(b[4:]))
		pos += 8
		if n > end-pos {
			return w, bad
		}
		switch string(b[:4]) {
		case "fmt ":
			if n < 16 {
				return w, bad
			}
			if _, err = f.ReadAt(b[:min(n, 40)], pos); err != nil {
				return w, err
			}
			w.Format = le.Uint16(b[:])
			w.Channels = le.Uint16(b[2:])
			w.Rate = le.Uint32(b[4:])
			w.Align = le.Uint16(b[12:])
			w.Bits = le.Uint16(b[14:])
			if w.Format == 0xfffe {
				if n < 40 || le.Uint16(b[16:]) < 22 {
					return w, bad
				}
				if string(b[26:40]) == "\x00\x00\x00\x00\x10\x00\x80\x00\x00\xaa\x00\x38\x9b\x71" {
					w.Format = le.Uint16(b[24:])
				}
			}
		case "data":
			w.Offset, w.Size = pos, n
		}
		if w.Offset != 0 && w.Align != 0 && w.Rate != 0 && w.Channels != 0 {
			// A 16-byte fmt chunk followed immediately by data leaves no
			// room for tags if the samples also end at the physical EOF.
			w.plainPCM = w.Format == 1 && w.Offset == 44 && end == info.Size() &&
				w.Offset+w.Size == end && w.Bits != 0 &&
				uint32(w.Align) == uint32(w.Channels)*((uint32(w.Bits)+7)/8) &&
				w.Size%int64(w.Align) == 0
			return w, nil
		}
		pos += n + n%2
	}
	return w, bad
}

func readWAV(f *os.File, path string, r *Report) (Tags, error) {
	var tags Tags
	w, err := ParseWave(f)
	if err != nil {
		return tags, err
	}
	if w.Format == 1 || w.Format == 3 {
		seconds := w.Size / int64(w.Align) / int64(w.Rate)
		tags.Length = fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
	}
	var raw map[string][]string
	if !w.plainPCM {
		raw, _, err = readProperties(path)
	}
	applyProperties(raw, &tags)
	if r != nil {
		format := fmt.Sprintf("0x%04X", w.Format)
		switch w.Format {
		case 1:
			format = "PCM"
		case 3:
			format = "IEEE float"
		}
		r.Headers["Formátum"] = "WAV · " + format
		r.Headers["Mintavétel"] = fmt.Sprintf("%d Hz", w.Rate)
		r.Headers["Csatornák"] = fmt.Sprint(w.Channels)
		r.Headers["Bitmélység"] = fmt.Sprintf("%d bit", w.Bits)
		r.Fields["Album előadója"] = tags.AlbumArtist
		for key, label := range map[string]string{"GENRE": "Műfaj", "COMMENT": "Megjegyzés", "COMPOSER": "Zeneszerző", "TRACKNUMBER": "Sorszám", "DISCNUMBER": "Lemez", "LYRICS": "Dalszöveg"} {
			r.Fields[label] = strings.Join(raw[key], ", ")
		}
		for k, v := range raw {
			if !isTraktor4(k) {
				r.Raw[k] = strings.Join(v, ", ")
			}
		}
	}
	return tags, err
}
