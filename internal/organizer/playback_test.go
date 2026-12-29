package organizer

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"go.senan.xyz/taglib"
)

func TestPlaybackRanges(t *testing.T) {
	for ext, mime := range map[string]string{".MP3": "audio/mpeg", ".flac": "audio/flac", ".wav": "audio/wav"} {
		t.Run(ext, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "sample"+ext)
			switch ext {
			case ".MP3":
				sampleTrack(t, path)
			case ".flac":
				data := append([]byte("fLaC\x80\x00\x00\x22"), make([]byte, 34)...)
				if err := os.WriteFile(path, data, 0600); err != nil {
					t.Fatal(err)
				}
			case ".wav":
				data := waveFixture(make([]byte, 256))
				if err := os.WriteFile(path, data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if ext != ".MP3" {
				if err := taglib.WriteTags(path, map[string][]string{"ARTIST": {"Artist"}, "TITLE": {"Title"}}, 0); err != nil {
					t.Fatal(err)
				}
			}
			const cover = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="
			image, err := base64.StdEncoding.DecodeString(cover)
			if err != nil {
				t.Fatal(err)
			}
			if err = taglib.WriteImage(path, image); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			c, err := ScanCatalog(root)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = c.PreparePlayback(1, "wrong"); err == nil {
				t.Fatal("stale track accepted")
			}
			p, err := c.PreparePlayback(1, path)
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			if ext == ".wav" {
				data = waveFixture(make([]byte, 256))
			}
			if p.Info.Cover != "data:image/png;base64,"+cover {
				t.Fatal("missing cover")
			}
			if p.Info.Artist != "Artist" || p.Info.Title != "Title" {
				t.Fatal(p.Info)
			}
			for _, test := range []struct {
				path, r string
				code    int
				want    []byte
			}{
				{p.route, "bytes=10-17", 206, data[10:18]},
				{p.route, "bytes=0-4", 206, data[:5]},
				{p.route, "bytes=-3", 206, data[len(data)-3:]},
				{p.route, "bytes=1000000-", 416, nil},
				{"/other", "", 404, nil},
			} {
				req := httptest.NewRequest(http.MethodGet, test.path, nil)
				req.Header.Set("Range", test.r)
				w := httptest.NewRecorder()
				p.ServeHTTP(w, req)
				if w.Code != test.code || test.want != nil && (w.Header().Get("Content-Type") != mime || !bytes.Equal(w.Body.Bytes(), test.want)) {
					t.Fatal(test.r, w.Code, w.Header())
				}
			}
		})
	}
}

func waveFixture(samples []byte) []byte {
	data := append([]byte("RIFF\x00\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x40\x1f\x00\x00\x80\x3e\x00\x00\x02\x00\x10\x00data\x00\x00\x00\x00"), samples...)
	binary.LittleEndian.PutUint32(data[4:], uint32(len(data)-8))
	binary.LittleEndian.PutUint32(data[40:], uint32(len(samples)))
	return data
}

func TestAnalysisTagSelection(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "test.mp3")
	sampleTrack(t, path)
	if err := taglib.WriteTags(path, map[string][]string{"BPM": {"137"}, "GENRE": {"Test"}}, 0); err != nil {
		t.Fatal(err)
	}
	c, err := ScanCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	p, source, err := c.PrepareAnalysis(1, path)
	if err != nil {
		t.Fatal(err)
	}
	p.Close()
	if source.BPM != "137" || source.URL == "" {
		t.Fatal(source)
	}
	if err = c.SaveAnalysis(p, "", "Am"); err != nil {
		t.Fatal(err)
	}
	tags, err := taglib.ReadTags(path)
	if err != nil || tags["BPM"][0] != "137" || tags["GENRE"][0] != "Test" || tags["INITIALKEY"][0] != "Am" {
		t.Fatal(tags, err)
	}
	p, _, err = c.PrepareAnalysis(1, path)
	if err != nil {
		t.Fatal(err)
	}
	p.Close()
	if err = os.WriteFile(path, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = c.SaveAnalysis(p, "128", ""); err == nil {
		t.Fatal("overwrote changed file")
	}
}
