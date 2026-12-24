package metadata

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestInspectHidesTraktor4(t *testing.T) {
	if !isTraktor4("traktor4") || isTraktor4("TRAKTOR4_NOTES") {
		t.Fatal("unexpected field filter")
	}
	var frames string
	for _, text := range []string{"Traktor4\x00opaque", "NOTE\x00TRAKTOR4"} {
		frames += "TXXX\x00\x00\x00" + string(rune(len(text)+1)) + "\x00\x00\x00" + text
	}
	path := filepath.Join(t.TempDir(), "example.mp3")
	data := "ID3\x03\x00\x00\x00\x00\x00" + string(rune(len(frames))) + frames
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := Inspect(f, path)
	if r.Warning != "" || len(r.Raw) != 1 || r.Raw["TXXX_0"] != "NOTE TRAKTOR4" {
		t.Fatal(r)
	}
}

func TestEmbeddedCoverIsSeparateFromFields(t *testing.T) {
	const png = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="
	data, err := base64.StdEncoding.DecodeString(png)
	if err != nil {
		t.Fatal(err)
	}
	payload := "\x00image/png\x00\x03\x00" + string(data)
	frame := "APIC\x00\x00\x00" + string(rune(len(payload))) + "\x00\x00" + payload
	path := filepath.Join(t.TempDir(), "cover.mp3")
	if err := os.WriteFile(path, []byte("ID3\x03\x00\x00\x00\x00\x00"+string(rune(len(frame)))+frame), 0600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := Inspect(f, path)
	if r.Cover != "data:image/png;base64,"+png || len(r.Raw) != 0 || r.Fields["Borító"] != "" || r.Warning != "" {
		t.Fatal(r)
	}
}
