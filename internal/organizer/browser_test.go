package organizer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBrowseScreen(t *testing.T) {
	path := t.TempDir()
	for _, name := range []string{"Alfa", "Beta", "Gamma", "Gamma/Album"} {
		if err := os.Mkdir(filepath.Join(path, name), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(path, "track.mp3"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	root, err := load(path)
	if err != nil {
		t.Fatal(err)
	}
	keys := strings.Fields("back down down open open open back back down files files drives")
	var frames []string
	result := browse(root, func() (int, int) { return 80, 6 }, func(s string) {
		if strings.Count(s, "\n") >= 6 {
			t.Fatalf("overflow: %s", s)
		}
		frames = append(frames, s)
	}, func() string { k := keys[0]; keys = keys[1:]; return k })
	if result != "drives" || strings.Contains(frames[0], "Gamma") || strings.Contains(frames[0], "Album") || strings.Contains(frames[3], "Alfa") {
		t.Fatal(frames)
	}
	for i, want := range []string{"> D Alfa", "> D Alfa", "> D Beta", "> D Gamma", "> D Album", "Üres mappa", "Üres mappa", "> D Album", "> D Gamma", ">   track.mp3", "> D Gamma", "> D Gamma"} {
		if !strings.Contains(frames[i], want) {
			t.Errorf("want %s in %s", want, frames[i])
		}
	}
}

func TestPagingAndColors(t *testing.T) {
	path := t.TempDir()
	for _, name := range []string{"Beta", "alfa"} {
		if err := os.Mkdir(filepath.Join(path, name), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(path, name+".mp3"), nil, 0644); err != nil {
			t.Fatal(err)
		}
	}
	root, err := load(path)
	if err != nil {
		t.Fatal(err)
	}
	keys := strings.Fields("pageDown pageDown pageUp pageUp escape")
	wants := []string{"\x1b[96m> D alfa", "\x1b[37m>   alfa.mp3", "\x1b[37m>   Beta.mp3", "\x1b[96m> D Beta", "\x1b[96m> D alfa"}
	browse(root, func() (int, int) { return 80, 6 }, func(s string) {
		if !strings.Contains(s, wants[0]) {
			t.Errorf("want %q in %q", wants[0], s)
		}
		wants = wants[1:]
	}, func() string { k := keys[0]; keys = keys[1:]; return k })
	if len(wants) != 0 {
		t.Fatal(wants)
	}
}

func TestLastFolder(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	if LastFolder() != "" {
		t.Fatal("unexpected saved path")
	}
	for _, name := range []string{"Élő zene", "Jazz"} {
		path := filepath.Join(dir, name)
		if err := SaveFolder(path); err != nil {
			t.Fatal(err)
		}
		if LastFolder() != path {
			t.Fatal(LastFolder())
		}
	}
	for _, want := range []string{"open", "escape", "exit"} {
		keys := []string{"down", want}
		if previousChoice(func() string { k := keys[0]; keys = keys[1:]; return k }) != want {
			t.Fatal(want)
		}
	}
}

func TestMusicToggleAcrossTabs(t *testing.T) {
	root := &node{name: "test"}
	keys := []string{"music", "tab", "music", "tab", "exit"}
	expected := []bool{false, true, true, false, false}
	browse(root, func() (int, int) { return 160, 10 }, func(s string) {
		if strings.Contains(s, "Artist") != expected[0] || !strings.Contains(s, "  T Név") || !strings.Contains(s, "Méret") {
			t.Fatal(s)
		}
		expected = expected[1:]
	}, func() string { k := keys[0]; keys = keys[1:]; return k })
}
