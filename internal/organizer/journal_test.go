package organizer

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestRecoverInterruptedMoves(t *testing.T) {
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("AppData", config)
	root := t.TempDir()
	names := []string{"moved.mp3", "waiting.mp3", "copy.mp3"}
	tracks := []string{}
	for _, name := range names {
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, []byte("audio"), 0600); err != nil {
			t.Fatal(err)
		}
		tracks = append(tracks, path)
	}
	if err := savePlaylists([]Playlist{{ID: "1", Name: "List", Tracks: tracks}}); err != nil {
		t.Fatal(err)
	}
	movedTo := filepath.Join("Artist", "Album", "moved.mp3")
	plan := &Plan{root: root, Items: []Proposal{
		{Source: names[0], Target: movedTo, extras: []Proposal{{Source: names[2]}}},
		{Source: names[1], Target: filepath.Join("Artist", "Album", "waiting.mp3")},
		{Source: "skipped.mp3", Reason: "skip"},
	}}
	journal, err := journalPath(root)
	if err != nil {
		t.Fatal(err)
	}
	if err = plan.writeJournal(journal); err != nil {
		t.Fatal(err)
	}
	// Stop after moving one file and removing its duplicate.
	target := filepath.Join(root, movedTo)
	if err = os.MkdirAll(filepath.Dir(target), 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.Rename(tracks[0], target); err != nil {
		t.Fatal(err)
	}
	if err = os.Remove(tracks[2]); err != nil {
		t.Fatal(err)
	}

	// Keep the journal until the drive and the playlists are available.
	offline := root + "-offline"
	if err = os.Rename(root, offline); err != nil {
		t.Fatal(err)
	}
	if n, err := RecoverMoves(); n != 0 || err != nil {
		t.Fatal(n, err)
	}
	if err = os.Rename(offline, root); err != nil {
		t.Fatal(err)
	}
	home, err := activeHome()
	if err != nil {
		t.Fatal(err)
	}
	lists := filepath.Join(home, "playlists.json")
	saved, err := os.ReadFile(lists)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(lists, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := RecoverMoves(); err == nil {
		t.Fatal("ignored unreadable playlists")
	}
	if result := plan.ApplyAndMark(); result.Error == "" || result.Moved != 0 {
		t.Fatal("replaced an unfinished journal", result)
	}
	if err = os.WriteFile(lists, saved, 0600); err != nil {
		t.Fatal(err)
	}

	if n, err := RecoverMoves(); n != 2 || err != nil {
		t.Fatal(n, err)
	}
	got, err := Playlists()
	if err != nil || !slices.Equal(got[0].Tracks, []string{target, tracks[1]}) {
		t.Fatal(got, err)
	}
	flags, _, err := readFlags()
	if err != nil || len(flags) != 2 {
		t.Fatal(flags, err)
	}
	if _, err = os.Lstat(journal); !os.IsNotExist(err) {
		t.Fatal("journal left behind", err)
	}
	if n, err := RecoverMoves(); n != 0 || err != nil {
		t.Fatal(n, err)
	}
}

func TestJournalRemovedAfterApply(t *testing.T) {
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("AppData", config)
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(filepath.Join(root, "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	plan := &Plan{root: root, Items: []Proposal{{Source: "a.txt", Target: filepath.Join("A", "a.txt"), original: info}}}
	if result := plan.ApplyAndMark(); result.Moved != 1 || result.Error != "" || result.Warning != "" {
		t.Fatal(result)
	}
	journal, err := journalPath(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = os.Lstat(journal); !os.IsNotExist(err) {
		t.Fatal("journal left behind", err)
	}
}
