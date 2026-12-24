package metadata

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/dhowden/tag"
	"go.senan.xyz/taglib"
)

type Report struct {
	Cover                string
	Tags                 Tags
	Fields, Headers, Raw map[string]string
	Warning              string
}

func Inspect(f *os.File, path string) Report {
	r := Report{Fields: map[string]string{}, Headers: map[string]string{}, Raw: map[string]string{}}
	if strings.EqualFold(filepath.Ext(path), ".wav") {
		r.Fields["Fájltípus"] = "WAV"
		var err error
		r.Tags, err = readWAV(f, path, &r)
		if err != nil {
			r.Warning = "A WAV-címkék nem olvashatók."
		}
		if image, err := taglib.ReadImage(path); err == nil {
			r.setCover(image)
		}
		return r
	}
	r.headers(f)
	tags, err := readFile(f, path, &r)
	r.Tags = tags
	// MP3 files may carry an older ID3v1 footer alongside the ID3v2 frames.
	if r.Headers["ID3 verzió"] != "" {
		if legacy, e := tag.ReadID3v1Tags(f); e == nil {
			for k, v := range legacy.Raw() {
				r.Raw["ID3v1 · "+k] = fmt.Sprint(v)
			}
		}
	}
	if err != nil {
		r.Warning = "A címkék beolvasása nem sikerült: " + err.Error()
	}
	return r
}

func (r *Report) collect(m tag.Metadata) {
	for k, v := range m.Raw() {
		// Vorbis uses the field name, ID3 custom frames use the description.
		switch strings.ToLower(k) {
		case "metadata_block_picture", "coverart", "coverartmime", "covr":
			continue
		}
		if isTraktor4(k) {
			continue
		}
		switch t := v.(type) {
		case *tag.Picture:
			continue
		case *tag.Comm:
			if isTraktor4(t.Description) {
				continue
			}
			r.Raw[k] = strings.TrimSpace(strings.Join([]string{t.Language, t.Description, t.Text}, " "))
		case []byte:
			r.Raw[k] = fmt.Sprintf("Bináris adat (%d bájt)", len(t))
		default:
			r.Raw[k] = fmt.Sprint(v)
		}
	}
	r.Fields["Címkeformátum"] = string(m.Format())
	r.Fields["Fájltípus"] = string(m.FileType())
	r.Fields["Album előadója"] = m.AlbumArtist()
	r.Fields["Zeneszerző"] = m.Composer()
	r.Fields["Műfaj"] = m.Genre()
	r.Fields["Megjegyzés"] = m.Comment()
	r.Fields["Dalszöveg"] = m.Lyrics()
	if p := m.Picture(); p != nil {
		r.setCover(p.Data)
	}
	r.Fields["Sorszám"] = position(m.Track())
	r.Fields["Lemez"] = position(m.Disc())
}

func isTraktor4(name string) bool {
	return strings.EqualFold(strings.TrimSpace(name), "TRAKTOR4")
}

func position(n, total int) string {
	if total > 0 {
		return fmt.Sprintf("%d / %d", n, total)
	}
	if n > 0 {
		return fmt.Sprint(n)
	}
	return ""
}

func (r *Report) setCover(data []byte) {
	mime := http.DetectContentType(data)
	switch mime {
	case "image/jpeg", "image/png", "image/gif", "image/webp", "image/bmp":
		r.Cover = "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
	}
}
