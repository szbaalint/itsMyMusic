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
}

var openPlaybackFile = os.Open

var previewTypes = map[string]string{".mp3": "audio/mpeg", ".flac": "audio/flac", ".wav": "audio/wav"}

// Open only a catalog entry, never a path supplied by the browser.
func (c *Catalog) PreparePlayback(id int, expected string) (*Playback, error) {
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
	report := metadata.Inspect(f, path)
	return &Playback{
		file: f, content: content, size: size, stat: stat, mime: mime, route: "/" + hex.EncodeToString(token[:]),
		Info: PlaybackInfo{
			Artist: report.Tags.Artist, Title: report.Tags.Title,
			Cover: report.Cover, Availability: availability(path, nil),
		},
	}, nil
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
