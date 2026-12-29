package organizer

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"itsMyMusic/internal/metadata"
)

type PlaybackInfo struct {
	URL, Artist, Title, Cover, Availability string
}

type Playback struct {
	Info        PlaybackInfo
	file        *os.File
	content     io.ReaderAt
	size        int64
	stat        os.FileInfo
	mime, route string
	server      *http.Server
	analysis    *TagReview
}

var openPlaybackFile = os.Open

var previewTypes = map[string]string{".mp3": "audio/mpeg", ".flac": "audio/flac", ".wav": "audio/wav"}

// Open only a catalog entry, never a path supplied by the browser.
func (c *Catalog) PreparePlayback(id int, expected string) (*Playback, error) {
	return c.prepareAudio(id, expected, false)
}

func (c *Catalog) prepareAudio(id int, expected string, analysis bool) (*Playback, error) {
	if c == nil || id < 0 || id >= len(c.paths) || c.paths[id] != expected {
		return nil, fmt.Errorf("A katalógus megváltozott. Válaszd ki újra a számot.")
	}
	path := c.paths[id]
	mime := previewTypes[strings.ToLower(filepath.Ext(path))]
	if mime == "" || !c.Library.Entries[id].Audio {
		return nil, fmt.Errorf("Nem lejátszható fájl.")
	}
	rel, err := filepath.Rel(c.Library.Root, path)
	if err != nil || !filepath.IsLocal(rel) {
		return nil, fmt.Errorf("Érvénytelen fájlútvonal.")
	}
	if err = checkParents(c.Library.Root, rel, false); err != nil {
		return nil, err
	}
	info, err := os.Lstat(path)
	if err != nil || !(&node{info: info}).file() {
		return nil, fmt.Errorf("A zenefájl nem érhető el.")
	}
	f, err := openPlaybackFile(path)
	if err != nil {
		return nil, err
	}
	stat, err := f.Stat()
	if err != nil || !os.SameFile(info, stat) || stat.Size() == 0 {
		f.Close()
		return nil, fmt.Errorf("A zenefájl üres vagy megváltozott.")
	}
	var token [24]byte
	if _, err = rand.Read(token[:]); err != nil {
		f.Close()
		return nil, err
	}
	var content io.ReaderAt = f
	size := stat.Size()
	if mime == "audio/wav" {
		content, size, err = newWavePreview(f)
		if err != nil {
			f.Close()
			return nil, err
		}
	}
	p := &Playback{file: f, content: content, size: size, stat: stat, mime: mime, route: "/" + hex.EncodeToString(token[:])}
	if !analysis {
		report := metadata.Inspect(f, path)
		p.Info = PlaybackInfo{Artist: report.Tags.Artist, Title: report.Tags.Title, Cover: report.Cover, Availability: availability(path, nil)}
	}
	return p, nil
}

// WebView2 buffers Wails asset responses. Serve only this track over loopback
// so seeks use byte ranges and the audio does not cross the JSON bridge.
func (p *Playback) Start() error {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	p.Info.URL = "http://" + listener.Addr().String() + p.route
	p.server = &http.Server{Handler: p, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	go p.server.Serve(listener)
	return nil
}

func (p *Playback) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != p.route || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
		http.NotFound(w, r)
		return
	}
	if p.analysis != nil {
		w.Header().Set("Access-Control-Allow-Origin", "http://wails.localhost")
	}
	w.Header().Set("Content-Type", p.mime)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, "", p.stat.ModTime(), io.NewSectionReader(p.content, 0, p.size))
}

func (p *Playback) Close() {
	if p == nil {
		return
	}
	if p.server != nil {
		p.server.Close()
	}
	p.file.Close()
}

// Analysis uses an independent, short-lived loopback stream. Keep the original
// file identity for the same stale-file checks used in the tag editor.
type AnalysisSource struct{ URL, BPM, InitialKey string }

func (c *Catalog) PrepareAnalysis(id int, expected string) (*Playback, AnalysisSource, error) {
	var source AnalysisSource
	path, err := c.trackPath(id)
	if err != nil || path != expected {
		return nil, source, fmt.Errorf("A katalógus megváltozott. Válaszd ki újra a számot.")
	}
	if availability(path, nil) == cloud {
		return nil, source, fmt.Errorf("Az elemzés előtt töltsd le a fájlt a felhőből.")
	}
	p, err := c.prepareAudio(id, expected, true)
	if err != nil {
		return nil, source, err
	}
	tags, _ := metadata.Read(path)
	if err = metadata.Supplement(path, &tags); err != nil {
		p.Close()
		return nil, source, err
	}
	p.analysis = &TagReview{ID: id, original: p.stat, Tags: tags}
	if err = p.Start(); err != nil {
		p.Close()
		return nil, source, err
	}
	return p, AnalysisSource{p.Info.URL, tags.BPM, tags.InitialKey}, nil
}

func (c *Catalog) SaveAnalysis(p *Playback, bpm, key string) error {
	row := *p.analysis
	if path, err := c.trackPath(row.ID); err != nil || path != p.file.Name() {
		return fmt.Errorf("A katalógus megváltozott. Válaszd ki újra a számot.")
	}
	row.Suggestions = map[string]metadata.Suggestion{}
	for field, value := range map[string]string{"BPM": bpm, "InitialKey": key} {
		if value != "" {
			if err := row.Tags.Edit(row.Suggestions, field, value); err != nil {
				return err
			}
		}
	}
	if len(row.Suggestions) == 0 {
		return nil
	}
	return c.saveTags(row)
}
