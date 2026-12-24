package organizer

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// Use the same ID3 fields but different trailing bytes, including groups
// whose members have the same size and different digests.
func collisionPlan(t *testing.T, suffixes ...string) *Plan {
	t.Helper()
	root := t.TempDir()
	for i, s := range suffixes {
		dir := filepath.Join(root, string(rune('a'+i)))
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "track.mp3")
		b := sampleTrack(t, path)
		if err := os.WriteFile(path, append(b, s...), 0600); err != nil {
			t.Fatal(err)
		}
	}
	c, err := ScanCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	var ids []int
	for _, e := range c.Library.Entries {
		if e.Dir && e.ID != 0 {
			ids = append(ids, e.ID)
		}
	}
	p, err := c.PlanFolders(ids)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestDuplicateCleanup(t *testing.T) {
	p := collisionPlan(t, "same", "same", "same")
	if p.Count != 1 || len(p.Items) != 1 || len(p.Removed) != 2 || len(p.Conflicts) != 0 {
		t.Fatal(p)
	}
	moved := map[string]string{}
	if r := p.apply(nil, moved); r.Error != "" || r.Moved != 1 || r.Warning != "" || len(moved) != 3 {
		t.Fatal(r, moved)
	}
	for _, item := range p.originals {
		if _, err := os.Stat(filepath.Join(p.root, filepath.Dir(item.Source))); !os.IsNotExist(err) {
			t.Fatal(item.Source, err)
		}
	}
	b, err := os.ReadFile(filepath.Join(p.root, p.Items[0].Target))
	if err != nil || !bytes.HasSuffix(b, []byte("same")) {
		t.Fatal(err)
	}
}

func TestConflictChoice(t *testing.T) {
	for _, keep := range []int{1, 2} {
		p := collisionPlan(t, "one", "two", "one")
		if len(p.Conflicts) != 1 || len(p.Conflicts[0].Versions) != 2 || p.Count != 0 {
			t.Fatal(p)
		}
		c := p.Conflicts[0]
		if r := p.Apply(); r.Error == "" || r.Moved != 0 {
			t.Fatal(r)
		}
		if err := p.ResolveConflicts([]ConflictDecision{{Keep: keep}}); err != nil {
			t.Fatal(err)
		}
		if len(p.Removed) != 2 || p.Count != 1 {
			t.Fatal(p)
		}
		for _, item := range p.originals {
			if _, err := os.Stat(filepath.Join(p.root, item.Source)); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := os.Stat(filepath.Join(p.root, "VA")); !os.IsNotExist(err) {
			t.Fatal("preview modified disk")
		}
		want, err := os.ReadFile(filepath.Join(p.root, c.Versions[keep-1].Source))
		if err != nil {
			t.Fatal(err)
		}
		if r := p.Apply(); r.Error != "" || r.Moved != 1 {
			t.Fatal(r)
		}
		got, err := os.ReadFile(filepath.Join(p.root, c.Target))
		if err != nil || !bytes.Equal(got, want) {
			t.Fatal("wrong version", err)
		}
		for _, item := range p.originals {
			if _, err := os.Stat(filepath.Join(p.root, item.Source)); !os.IsNotExist(err) {
				t.Fatal(item.Source, err)
			}
		}
	}
}

func TestConflictNames(t *testing.T) {
	p := collisionPlan(t, "one", "longer")
	for _, bad := range []string{"", "../escape.mp3", "sub\\escape.mp3", "A.mp3", "a.MP3", "CON.mp3", "other.wav"} {
		if err := p.ResolveConflicts([]ConflictDecision{{Names: []string{"a.mp3", bad}}}); err == nil || len(p.Conflicts) != 1 || p.Count != 0 {
			t.Fatal(bad, err)
		}
	}
	all := []ConflictDecision{{Names: []string{"a.mp3", "b.mp3"}}}
	if err := p.ResolveConflicts(all); err != nil {
		t.Fatal(err)
	}
	if err := p.Retarget(false, "", false, false); err != nil || len(p.Conflicts) != 0 || p.Count != 2 {
		t.Fatal(err, p)
	}
	if r := p.Apply(); r.Error != "" || r.Moved != 2 {
		t.Fatal(r)
	}
	for _, name := range all[0].Names {
		if _, err := os.Stat(filepath.Join(p.root, name)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestChangedDuplicateAbortsBeforeMove(t *testing.T) {
	p := collisionPlan(t, "one", "one")
	extra := p.Items[0].extras[0]
	path := filepath.Join(p.root, extra.Source)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	b[len(b)-1] ^= 1
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	stamp := extra.original.ModTime()
	if err = os.Chtimes(path, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	if r := p.Apply(); r.Moved != 0 || r.Error == "" {
		t.Fatal(r)
	}
	for _, item := range p.originals {
		if _, err = os.Stat(filepath.Join(p.root, item.Source)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMergedPlaylistPaths(t *testing.T) {
	testPreferences(t)
	p := collisionPlan(t, "same", "same")
	paths := []string{filepath.Join(p.root, p.originals[0].Source), filepath.Join(p.root, p.originals[1].Source)}
	if err := savePlaylists([]Playlist{{Tracks: paths, Order: paths, TrackLinks: map[string][]string{"id": paths}}}); err != nil {
		t.Fatal(err)
	}
	if result := p.ApplyAndMark(); result.Error != "" || result.Warning != "" {
		t.Fatal(result)
	}
	lists, err := Playlists()
	if err != nil || len(lists) != 1 {
		t.Fatal(err)
	}
	for _, group := range [][]string{lists[0].Tracks, lists[0].Order, lists[0].TrackLinks["id"]} {
		if len(group) != 1 || group[0] != filepath.Join(p.root, p.Items[0].Target) {
			t.Fatal(group)
		}
	}
}

func TestConflictChoiceSurvivesCollectionEdits(t *testing.T) {
	p := collisionPlan(t, "one", "two", "one")
	chosen := p.Conflicts[0].Versions[1].Source
	if err := p.ResolveConflicts([]ConflictDecision{{Keep: 2}}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", "M", "Music"} {
		if err := p.Retarget(true, name, true, false); err != nil {
			t.Fatal(err)
		}
		if len(p.Conflicts) != 0 || p.Count != 1 || p.Items[0].Source != chosen || len(p.Removed) != 2 || filepath.Dir(p.Items[0].Target) != filepath.Join(name, "Artist") {
			t.Fatal(p)
		}
	}
	if r := p.Apply(); r.Error != "" || r.Moved != 1 {
		t.Fatal(r)
	}
}

func TestConflictDecisionChecksNewDestination(t *testing.T) {
	p := collisionPlan(t, "one", "two")
	if err := p.ResolveConflicts([]ConflictDecision{{Names: []string{"a.mp3", "b.mp3"}}}); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(p.root, "Taken")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	sampleTrack(t, filepath.Join(dir, "b.mp3"))
	if err := p.Retarget(true, "Taken", false, false); err != nil || len(p.Conflicts) != 1 || p.Count != 0 {
		t.Fatal(err, p)
	}
	if err := p.Retarget(true, "Free", false, false); err != nil || len(p.Conflicts) != 0 || p.Count != 2 {
		t.Fatal(err, p)
	}
}

func TestChangedVersionNeedsNewDecision(t *testing.T) {
	p := collisionPlan(t, "one", "two")
	changed := p.Conflicts[0].Versions[1]
	if err := p.ResolveConflicts([]ConflictDecision{{Keep: 1}}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(p.root, changed.Source)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data[len(data)-1] ^= 1
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	stamp := changed.original.ModTime()
	if err = os.Chtimes(path, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	if err = p.Retarget(true, "New", false, false); err != nil || len(p.Conflicts) != 1 || len(p.Removed) != 0 {
		t.Fatal(err, p)
	}
}
