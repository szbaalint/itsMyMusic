package organizer

import (
	"bytes"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExportPlaylist(t *testing.T) {
	testPreferences(t)
	root, dest := t.TempDir(), t.TempDir()
	a, b := filepath.Join(root, "A & B.mp3"), filepath.Join(root, "Z.mp3")
	original := sampleTrack(t, a)
	sampleTrack(t, b)
	c, err := ScanCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if err = savePlaylists([]Playlist{{ID: "test", Name: "Mix & Fun", Tracks: []string{a, b}}}); err != nil {
		t.Fatal(err)
	}
	ids := map[string]int{}
	for i, path := range c.paths {
		ids[path] = i
	}
	tracks := []ExportTrack{{ID: ids[b], Title: "<Z>"}, {ID: ids[a]}}
	read := func(path string) []byte {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	approve := false
	calls := 0
	export := func(format string, copyFiles bool) string {
		t.Helper()
		path, err := c.ExportPlaylist(dest, "test", format, copyFiles, tracks, func(path string) (bool, error) {
			calls++
			if path != filepath.Join(dest, "Mix & Fun.m3u") {
				t.Fatal(path)
			}
			return approve, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return path
	}
	first := export("m3u", false)
	existing := filepath.Join(dest, filepath.Base(a))
	if err = os.WriteFile(existing, []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	if export("m3u", true) != "" || calls != 1 {
		t.Fatal("cancel failed")
	}
	if string(read(first)) != "#EXTM3U\r\n"+b+"\r\n"+a+"\r\n" {
		t.Fatal("original changed")
	}
	approve = true
	second := export("m3u", true)
	if first != second || calls != 2 || string(read(second)) != "#EXTM3U\r\nZ.mp3\r\nA & B (2).mp3\r\n" {
		t.Fatal("incorrect M3U references")
	}
	if !bytes.Equal(read(filepath.Join(dest, "A & B (2).mp3")), original) || string(read(existing)) != "existing" || !bytes.Equal(read(a), original) {
		t.Fatal("incorrect copy")
	}
	var nml struct {
		Entries []struct {
			Title    string `xml:"TITLE,attr"`
			Location struct {
				File   string `xml:"FILE,attr"`
				Dir    string `xml:"DIR,attr"`
				Volume string `xml:"VOLUME,attr"`
			} `xml:"LOCATION"`
		} `xml:"COLLECTION>ENTRY"`
		Keys []struct {
			Key string `xml:"KEY,attr"`
		} `xml:"PLAYLISTS>NODE>SUBNODES>NODE>PLAYLIST>ENTRY>PRIMARYKEY"`
	}
	if err = xml.Unmarshal(read(export("nml", true)), &nml); err != nil {
		t.Fatal(err)
	}
	if len(nml.Entries) != 2 || len(nml.Keys) != 2 || nml.Entries[0].Title != "<Z>" || nml.Entries[1].Location.File != "A & B (3).mp3" {
		t.Fatal(nml)
	}
	for i, e := range nml.Entries {
		loc := e.Location
		if nml.Keys[i].Key != loc.Volume+loc.Dir+loc.File || !strings.Contains(loc.Dir, "/:") {
			t.Fatal(loc)
		}
		read(filepath.Join(dest, loc.File))
	}
}

func TestExportKeepsPlaylistOnFailure(t *testing.T) {
	testPreferences(t)
	root, dest := t.TempDir(), t.TempDir()
	audio := filepath.Join(root, "local.mp3")
	sampleTrack(t, audio)
	c, err := ScanCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if err = savePlaylists([]Playlist{{ID: "test", Name: "Mix", Tracks: []string{audio}}}); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dest, "Mix.nml")
	if err = os.WriteFile(target, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	run := func(confirm func(string) (bool, error), want string) {
		t.Helper()
		_, err := c.ExportPlaylist(dest, "test", "nml", false, []ExportTrack{{ID: 1}}, confirm)
		if err == nil {
			t.Fatal("expected failure")
		}
		data, err := os.ReadFile(target)
		if err != nil || string(data) != want {
			t.Fatal(string(data), err)
		}
	}
	bin := recycle
	defer func() { recycle = bin }()
	recycle = func(path string) error {
		if path == target {
			return os.ErrPermission
		}
		return bin(path)
	}
	run(func(string) (bool, error) { return true, nil }, "original")
	recycle = bin
	run(func(path string) (bool, error) { return true, os.WriteFile(path, []byte("new"), 0600) }, "new")
}
