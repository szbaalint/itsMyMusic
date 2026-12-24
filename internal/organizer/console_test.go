package organizer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBrowse(t *testing.T) {
	root := t.TempDir()
	album := filepath.Join(root, "Élő zene")
	if err := os.Mkdir(album, 0755); err != nil {
		t.Fatal(err)
	}
	song := filepath.Join(album, "Ősz.mp3")
	if err := os.WriteFile(song, []byte("abc"), 0644); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	Run(strings.NewReader(song+"\n\""+root+"\"\nfa\n99\n1\n1\n..\n1\n/\nq\n"), &out, "")
	for _, want := range []string{"Nem mappa", "└── Ősz.mp3  3 bájt", "Érvénytelen", song + "  3 bájt"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in %s", want, out.String())
		}
	}
	if strings.Count(out.String(), root+" [mappa") != 3 {
		t.Fatal(out.String())
	}
}

func TestLinkCycle(t *testing.T) {
	root := t.TempDir()
	if err := os.Symlink(root, filepath.Join(root, "loop")); err != nil {
		t.Skip(err)
	}
	n, err := load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(n.children) != 1 || n.children[0].directory() {
		t.Fatal("followed directory link")
	}
}
