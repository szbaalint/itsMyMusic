package main

import (
	_ "embed"
	"net"
	"net/http"
	"sync"
	"time"
)

// Serve only a static SDK host on a separate origin. The loopback server
// has no endpoints for tokens, playback commands or local files.
//
//go:embed frontend/src/spotifyFrame.js
var frameScript []byte

type spotifyFrame struct {
	mu     sync.Mutex
	server *http.Server
	url    string
}

func (d *Desktop) SpotifyPlaybackToken() (string, error) {
	return d.spotify.PlaybackToken(d.ctx)
}

func (d *Desktop) SpotifyFrameURL() (string, error) {
	frame := &d.sdk
	frame.mu.Lock()
	defer frame.mu.Unlock()
	if frame.server != nil {
		return frame.url, nil
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	host := listener.Addr().String()
	frame.url = "http://" + host
	frame.server = &http.Server{ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Host != host {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(`<!doctype html><meta charset="UTF-8"><script defer src="/player.js"></script>`))
		case "/player.js":
			w.Header().Set("Content-Type", "text/javascript")
			w.Write(frameScript)
		default:
			http.NotFound(w, r)
		}
	})}
	go frame.server.Serve(listener)
	return frame.url, nil
}

func (f *spotifyFrame) close() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.server != nil {
		f.server.Close()
		f.server = nil
	}
}
