package organizer

import (
	"os"
	"path/filepath"
	"testing"
)

func testPreferences(t *testing.T) Preferences {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("AppData", dir)
	p, err := LoadPreferences()
	if err != nil || p.Home != filepath.Join(dir, "itsMyMusic") || p.Workers() != 4 || p.CheckUpdates {
		t.Fatal(p, err)
	}
	return p
}

func TestPreferencesMigration(t *testing.T) {
	p := testPreferences(t)
	base := p.Home
	folder := t.TempDir()
	if err := SaveFolder(folder); err != nil {
		t.Fatal(err)
	}
	if err := updateFlags(map[string]bool{folder: true}); err != nil {
		t.Fatal(err)
	}
	p.Home = filepath.Join(t.TempDir(), "Saját mappa")
	p.Threads = 7
	p.CheckUpdates = true
	p.UpdateURL = "https://github.com/example/music/releases"
	if err := SavePreferences(p); err != nil {
		t.Fatal(err)
	}
	got, err := LoadPreferences()
	if err != nil || got != p || got.Workers() != 7 || LastFolder() != folder {
		t.Fatal(got, err)
	}
	flags, path, err := readFlags()
	if _, ok := flags[flagKey(folder)]; err != nil || !ok || filepath.Dir(path) != p.Home {
		t.Fatal(flags, path, err)
	}
	next := t.TempDir()
	if err := SaveFolder(next); err != nil {
		t.Fatal(err)
	}
	p.Home = base
	p.Parallel = false
	if err := SavePreferences(p); err != nil {
		t.Fatal(err)
	}
	got, err = LoadPreferences()
	if err != nil || got != p || got.Workers() != 1 || LastFolder() != next {
		t.Fatal(got, err)
	}
}
func TestPreferencesRejectInvalid(t *testing.T) {
	p := testPreferences(t)
	invalid := p
	invalid.Threads = 33
	if SavePreferences(invalid) == nil {
		t.Fatal("threads")
	}
	invalid = p
	invalid.CheckUpdates = true
	for _, url := range []string{"", "hello", "https://example.org/latest.exe", "file:///update.exe", "https://"} {
		invalid.UpdateURL = url
		if SavePreferences(invalid) == nil {
			t.Fatal(url)
		}
	}
	invalid = p
	invalid.Home = t.TempDir()
	if err := os.WriteFile(filepath.Join(invalid.Home, "settings.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if SavePreferences(invalid) == nil {
		t.Fatal("unrelated directory")
	}
	if got, err := LoadPreferences(); err != nil || got != p {
		t.Fatal(got, err)
	}
}

func TestRenamedProfile(t *testing.T) {
	for _, custom := range []bool{false, true} {
		base := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", base)
		t.Setenv("AppData", base)
		old := filepath.Join(base, "MusicOrganizer")
		if err := os.Mkdir(old, 0700); err != nil {
			t.Fatal(err)
		}
		source, want := old, filepath.Join(base, "itsMyMusic")
		if custom {
			source = t.TempDir()
			want = source
		}
		for file, data := range map[string]string{
			filepath.Join(old, "home.txt"):           source,
			filepath.Join(source, "settings.json"):   `{"Threads":7}`,
			filepath.Join(source, "playlists.json"):  `[{"Name":"Mix"}]`,
			filepath.Join(source, "last-folder.txt"): base,
		} {
			if err := os.WriteFile(file, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
		}
		p, err := LoadPreferences()
		if err != nil || p.Home != want || p.Threads != 7 || LastFolder() != base {
			t.Fatal(p, err)
		}
		lists, err := Playlists()
		if err != nil || len(lists) != 1 || lists[0].Name != "Mix" {
			t.Fatal(lists, err)
		}
		p.Threads = 5
		if err := SavePreferences(p); err != nil {
			t.Fatal(err)
		}
		if got, err := LoadPreferences(); err != nil || got.Threads != 5 {
			t.Fatal(got, err)
		}
	}
}

func TestLanguagePreference(t *testing.T) {
	p := testPreferences(t)
	if p.Language != "en" {
		t.Fatal(p.Language)
	}
	if err := os.MkdirAll(p.Home, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.Home, "settings.json"), []byte(`{"Threads":7}`), 0600); err != nil {
		t.Fatal(err)
	}
	p, err := LoadPreferences()
	if err != nil || p.Language != "en" || p.Threads != 7 {
		t.Fatal(p, err)
	}
	for _, language := range []string{"hu", "en"} {
		p.Language = language
		if err := SavePreferences(p); err != nil {
			t.Fatal(err)
		}
		if got, err := LoadPreferences(); err != nil || got != p {
			t.Fatal(got, err)
		}
	}
	p.Language = "invalid"
	if SavePreferences(p) == nil {
		t.Fatal("invalid language accepted")
	}
}
