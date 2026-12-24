package metadata

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestTagLength(t *testing.T) {
	for input, want := range map[string]string{"01:02:03.999": "62:03", "4:05": "4:05", "245000": "", "3:70": "", "+3:10": "", "3:+5": "", "": ""} {
		if got := tagLength(map[string]interface{}{"duration": input}); got != want {
			t.Errorf("%q got %q", input, got)
		}
	}
}

func TestFlacLength(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sample.flac")
	header := make([]byte, 42)
	copy(header, "fLaC\x80\x00\x00\x22")
	binary.BigEndian.PutUint64(header[18:], uint64(44100)<<44|19159392)
	if err := os.WriteFile(path, header, 0600); err != nil {
		t.Fatal(err)
	}
	tags, err := Read(path)
	if err != nil || tags.Length != "7:14" {
		t.Fatalf("%+v %v", tags, err)
	}
}

func TestMP3Length(t *testing.T) {
	path := filepath.Join(t.TempDir(), "song.mp3")
	// 320 kbps at 48 kHz, with leading ID3v2 and trailing ID3v1.
	data := make([]byte, 10+40000*3+128)
	copy(data, "ID3\x03")
	for i := 10; i < len(data)-128; i += 960 {
		copy(data[i:], "\xff\xfb\xe4\x00")
	}
	copy(data[len(data)-128:], "TAG")
	for _, want := range []string{"0:03", "1:00", ""} {
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		got := mp3Length(f)
		f.Close()
		if got != want {
			t.Fatalf("got %q want %q", got, want)
		}
		if want == "0:03" {
			copy(data[46:], "Xing\x00\x00\x00\x01")
			binary.BigEndian.PutUint32(data[54:], 2500)
		} else {
			data[0] = 0
			data[10] = 0
		}
	}
}
