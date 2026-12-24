package metadata

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"github.com/dhowden/tag"
)

type Tags struct {
	Artist, Title, Album, Length, Year          string
	AlbumArtist, CatalogNumber, InitialKey, BPM string
	TrackNumber                                 int
	// The file holds a value that must not be replaced by a guess, such as "A1".
	keepTrack, keepYear bool
}

func cleanTag(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s))
}

func Supports(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".wav", ".mp3", ".mp2", ".aac", ".flac", ".ogg", ".m4a", ".mp4", ".dsf":
		return true
	default:
		return false
	}
}

// STREAMINFO is the first FLAC metadata block. ReadAt leaves the tag reader's
// position unchanged and does not require decoding audio frames.
func flacLength(f *os.File) string {
	var header [42]byte
	if _, err := f.ReadAt(header[:], 0); err != nil || string(header[:4]) != "fLaC" || binary.BigEndian.Uint32(header[4:8])&0x7fffffff != 34 {
		return ""
	}
	packed := binary.BigEndian.Uint64(header[18:26])
	rate := packed >> 44
	samples := packed & ((1 << 36) - 1)
	if rate == 0 || samples == 0 {
		return ""
	}
	seconds := samples / rate
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}

func Read(path string) (result Tags, err error) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	return ReadFile(f, path)
}

func ReadFile(f *os.File, path string) (result Tags, err error) {
	if strings.EqualFold(filepath.Ext(path), ".wav") {
		return readWAV(f, path, nil)
	}
	return readFile(f, path, nil)
}

func readFile(f *os.File, path string, report *Report) (result Tags, err error) {
	// Keep malformed metadata in one track from interrupting browsing.
	defer func() {
		if recover() != nil {
			result = Tags{}
			err = fmt.Errorf("sérült címke")
		}
	}()
	if strings.EqualFold(filepath.Ext(path), ".flac") {
		result.Length = flacLength(f)
	}
	m, err := tag.ReadFrom(f)
	if err == tag.ErrNoTagsFound {
		if strings.EqualFold(filepath.Ext(path), ".mp3") {
			result.Length = mp3Length(f)
		}
		return result, nil
	}
	if err != nil {
		return
	}
	if report != nil {
		report.collect(m)
	}
	result.Artist = cleanTag(m.Artist())
	result.Title = cleanTag(m.Title())
	result.Album = cleanTag(m.Album())
	raw := m.Raw()
	result.AlbumArtist = cleanTag(m.AlbumArtist())
	result.TrackNumber, _ = m.Track()
	result.BPM = customField(raw, "TBPM", "TBP", "BPM", "TEMPO", "BEATS PER MINUTE", "tmpo")
	if tempo, ok := raw["tmpo"].(int); ok && tempo > 0 && result.BPM == "" {
		result.BPM = strconv.Itoa(tempo)
	}
	result.InitialKey = customField(raw, "TKEY", "TKE", "INITIALKEY", "KEY")
	result.CatalogNumber = customField(raw, "CATALOGNUMBER", "CATALOGNO", "CATALOG", "CATALOGUE NUMBER", "CATNO")
	if result.AlbumArtist == "" {
		result.AlbumArtist = customField(raw, "ALBUMARTIST")
	}
	if result.TrackNumber == 0 {
		number, _, _ := strings.Cut(customField(raw, "TRACKNUMBER", "TRCK", "TRK"), "/")
		result.TrackNumber, _ = strconv.Atoi(strings.TrimSpace(number))
	}
	for _, key := range []string{"TDRL", "TDRC", "TYER", "TYE"} {
		value, _ := raw[key].(string)
		if len(value) >= 4 {
			if year, err := strconv.Atoi(value[:4]); err == nil && year >= 1000 {
				result.Year = value[:4]
				break
			}
		}
	}
	if result.Year == "" && m.Year() > 0 {
		result.Year = strconv.Itoa(m.Year())
	}
	if length := tagLength(raw); length != "" {
		result.Length = length
	} else if strings.EqualFold(filepath.Ext(path), ".mp3") {
		result.Length = mp3Length(f)
	}
	return
}

func tagLength(raw map[string]interface{}) string {
	// Standard ID3v2 lengths are milliseconds, including ID3v2.2 TLE.
	for _, key := range []string{"TLEN", "TLE"} {
		value, _ := raw[key].(string)
		if ms, err := strconv.ParseInt(cleanTag(value), 10, 64); err == nil && ms > 0 {
			return fmt.Sprintf("%d:%02d", ms/60000, ms/1000%60)
		}
	}
	// Custom fields have no standard unit. Accept only explicit clock times.
	for key, value := range raw {
		text, _ := value.(string)
		if field, ok := value.(*tag.Comm); ok && strings.HasPrefix(key, "TXX") {
			key, text = field.Description, field.Text
		}
		if !strings.EqualFold(key, "DURATION") && !strings.EqualFold(key, "LENGTH") {
			continue
		}
		parts := strings.Split(cleanTag(text), ":")
		if len(parts) != 2 && len(parts) != 3 {
			continue
		}
		seconds, fraction, decimal := strings.Cut(parts[len(parts)-1], ".")
		if decimal && (fraction == "" || strings.Trim(fraction, "0123456789") != "") {
			continue
		}
		parts[len(parts)-1] = seconds
		total := 0
		for i, part := range parts {
			n, err := strconv.Atoi(part)
			if err != nil || strings.Trim(part, "0123456789") != "" || n > 99999 || (i > 0 && n >= 60) {
				total = 0
				break
			}
			total = total*60 + n
		}
		if total > 0 {
			return fmt.Sprintf("%d:%02d", total/60, total%60)
		}
	}
	return ""
}

// Vorbis fields are named directly. ID3 TXXX stores the name in Description.
func customField(raw map[string]interface{}, names ...string) string {
	for _, name := range names {
		for key, value := range raw {
			text, _ := value.(string)
			if frame, ok := value.(*tag.Comm); ok && strings.HasPrefix(key, "TXX") {
				key, text = frame.Description, frame.Text
			}
			if normalizeField(key) == normalizeField(name) && cleanTag(text) != "" {
				return cleanTag(text)
			}
		}
	}
	return ""
}

func normalizeField(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToUpper(r)
		}
		return -1
	}, s)
}
