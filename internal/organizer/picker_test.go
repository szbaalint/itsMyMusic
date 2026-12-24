package organizer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPicker(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	for _, name := range []string{"Album", "Zene", "Zene/Élő"} {
		if err := os.Mkdir(filepath.Join(b, name), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(b, "0.mp3"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	drives := func() ([]string, error) { return []string{a, b, filepath.Join(a, "missing")}, nil }
	for _, c := range []struct{ keys, want string }{
		{"choose open choose", a},
		{"pageDown pageUp down open choose", b},
		{"open drives down open down open choose", filepath.Join(b, "Zene")},
		{"down open down open back open open open choose", filepath.Join(b, "Zene", "Élő")},
		{"down down open up open choose", b},
		{"back up open back exit", ""},
	} {
		keys := strings.Fields(c.keys)
		got, err := pick(func() (int, int) { return 80, 6 }, drives, func(s string) {
			if strings.Contains(s, "0.mp3") {
				t.Fatal(s)
			}
		}, func() string {
			if len(keys) == 0 {
				t.Fatal("missing selection")
			}
			k := keys[0]
			keys = keys[1:]
			return k
		})
		if err != nil || got != c.want || len(keys) != 0 {
			t.Errorf("%s: got %q, want %q (%v)", c.keys, got, c.want, err)
		}
	}
}
