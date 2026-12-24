package organizer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"itsMyMusic/internal/metadata"
)

func TestSearchTabs(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"A/ÉLŐ Zene.mp3", "B/Album/élő zene.MP3", "Élő Zene/other.txt"} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	root, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	steps := []struct{ want, key string }{
		{"[Mappák]", "tab"}, {"Még nincs keresés", "tab"},
		{"[Mappák]", "open"}, {"ÉLŐ Zene", "search:Ő zE"},
		{"1/3", "down"}, {"2/3", "tab"}, {"ÉLŐ Zene", "tab"},
		{"2/3", "open"}, {">   élő zene.MP3", "back"}, {"> D Album", "tab"},
		{"2/3", "search:missing"}, {"Nincs találat", "open"}, {"Nincs találat", "tab"},
		{"> D Album", "exit"},
	}
	browse(root, func() (int, int) { return 100, 10 }, func(s string) {
		if !strings.Contains(s, steps[0].want) {
			t.Fatalf("expected %q in %s", steps[0].want, s)
		}
	}, func() string { k := steps[0].key; steps = steps[1:]; return k })
	if len(steps) != 0 {
		t.Fatal(steps)
	}
}
func TestSearchPrompt(t *testing.T) {
	for _, test := range []struct {
		keys []string
		want string
	}{
		{[]string{"I", "s", " ", "Ő", "x", "back", "q", "open"}, "search:Is Őq"},
		{[]string{"s", "escape"}, "cancel"},
	} {
		got := searchPrompt(20, func(string) {}, func() string { k := test.keys[0]; test.keys = test.keys[1:]; return k })
		if got != test.want {
			t.Fatal(got)
		}
	}
}

func TestResultColumnsAndActiveTab(t *testing.T) {
	dir := t.TempDir()
	relative := filepath.Join("Jazz", "Élő")
	album := filepath.Join(dir, relative)
	if err := os.MkdirAll(album, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(album, "A.mp3"), make([]byte, 1024), 0600); err != nil {
		t.Fatal(err)
	}
	root, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := search(root, "mp3")
	r.hits[0].file.music = metadata.Tags{Artist: "Ella", Title: "Track", Album: "Live", Length: "3:15", Year: "1960"}
	for _, width := range []int{80, 130, 170} {
		for _, music := range []bool{false, true} {
			r.music = music
			lines := strings.Split(r.screen(width, 12), "\n")
			if !strings.Contains(lines[0], "\x1b[1;30;106m[Találatok]\x1b[0m") {
				t.Fatal(lines[0])
			}
			header, row := lines[3], strings.TrimPrefix(lines[4], "\x1b[37m")
			if !strings.Contains(header, "Mappa") || !strings.Contains(row, "A.mp3") || !strings.Contains(row, relative) {
				t.Fatal(header, row)
			}
			if len([]rune(strings.Split(header, "Mappa")[0])) != len([]rune(strings.Split(row, relative)[0])) {
				t.Fatal(header, row)
			}
			if music && (!strings.Contains(header, "Artist") || !strings.Contains(row, "3:15")) {
				t.Fatal(header, row)
			}
			if (!music || width >= 130) && (!strings.Contains(header, "Méret") || !strings.Contains(row, "1,00 KB")) {
				t.Fatal(header, row)
			}
		}
	}
	if !strings.Contains(tabBar(80, false), "\x1b[1;30;106m[Mappák]\x1b[0m") {
		t.Fatal("inactive folder tab")
	}
}

func TestFolderSearchLocation(t *testing.T) {
	dir := t.TempDir()
	album := filepath.Join(dir, "Artist", "Album")
	if err := os.MkdirAll(album, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(album, "album.mp3"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	root, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	hits := search(root, "ALB").hits
	if len(hits) != 2 || !hits[0].file.directory() || !hits[1].file.file() {
		t.Fatal(hits)
	}
	for _, h := range hits {
		stack := h.location(root)
		if len(stack) != 3 || stack[2].path != album {
			t.Fatal(stack)
		}
	}
}

func TestSearchWords(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "01. Hedflux - Music Is My Weapon (Far Too Loud Remix).mp3"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	root, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	root.children[0].music = metadata.Tags{Album: "Test Album", CatalogNumber: "ABC123"}
	for q, want := range map[string]int{"hedflux loud": 1, " LOUD  hedflux\talbum abc123": 1, "hedflux missing": 0, "  ": 0} {
		if got := len(search(root, q).hits); got != want {
			t.Errorf("%q: got %d, want %d", q, got, want)
		}
	}
}
