package organizer

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestPlaylistLifecycle(t *testing.T) {
	prefs := testPreferences(t)
	root := t.TempDir()
	original := sampleTrack(t, filepath.Join(root, "old.mp3"))
	c, err := ScanCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	change := func(action, id, value string, track int) []Playlist {
		t.Helper()
		lists, err := c.ChangePlaylist(action, id, value, track)
		if err != nil {
			t.Fatal(err)
		}
		return lists
	}
	lists := change("create", "", " Kedvencek ", -1)
	id := lists[0].ID
	if lists[0].Name != "Kedvencek" || len(lists[0].Tracks) != 0 || lists[0].Modified == 0 {
		t.Fatal(lists)
	}
	change("add", id, "[1]", -1)
	for _, tc := range []struct {
		action, id, value string
		track             int
	}{
		{"create", "", "KEDVENCEK", -1}, {"rename", id, " ", -1}, {"add", id, "[1]", -1}, {"add", id, "[0]", -1}, {"add", id, "[]", -1}, {"add", id, "", -1}, {"delete", "unknown", "", -1},
	} {
		if _, err := c.ChangePlaylist(tc.action, tc.id, tc.value, tc.track); err == nil {
			t.Fatal(tc)
		}
	}
	change("rename", id, "Esti zene", -1)
	lists = change("create", "", "Második", 1)
	if len(lists) != 2 || len(lists[1].Tracks) != 1 {
		t.Fatal(lists)
	}
	contents, err := os.ReadDir(root)
	if err != nil || len(contents) != 1 {
		t.Fatal(contents, err)
	}
	prefs.Home = t.TempDir()
	if err = SavePreferences(prefs); err != nil {
		t.Fatal(err)
	}
	plan := previewRoot(t, root)
	if result := plan.ApplyAndMark(); result.Moved != 1 || result.Error != "" || result.Warning != "" {
		t.Fatal(result)
	}
	target := filepath.Join(root, plan.Items[0].Target)
	lists, err = Playlists()
	if err != nil || len(lists) != 2 || lists[0].Name != "Esti zene" {
		t.Fatal(lists, err)
	}
	for _, list := range lists {
		if len(list.Tracks) != 1 || list.Tracks[0] != target {
			t.Fatal(list)
		}
	}
	lists = change("remove", id, target, -1)
	if len(lists[0].Tracks) != 0 || len(lists[1].Tracks) != 1 {
		t.Fatal(lists)
	}
	change("delete", lists[1].ID, "", -1)
	change("delete", id, "", -1)
	if got, err := Playlists(); err != nil || len(got) != 0 {
		t.Fatal(got, err)
	}
	if got, err := os.ReadFile(target); err != nil || !bytes.Equal(got, original) {
		t.Fatal("track modified", err)
	}
}

func TestPlaylistOrder(t *testing.T) {
	testPreferences(t)
	root := t.TempDir()
	for _, name := range []string{"A.mp3", "B.mp3", "C.mp3", "D.mp3"} {
		sampleTrack(t, filepath.Join(root, name))
	}
	c, err := ScanCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	lists, err := c.ChangePlaylist("create", "", "Mix", 1)
	if err != nil {
		t.Fatal(err)
	}
	id := lists[0].ID
	// Existing and repeated tracks are skipped. An invalid one rejects the batch.
	if _, err = c.ChangePlaylist("add", id, "[2,0]", -1); err == nil {
		t.Fatal("added a folder")
	}
	lists, err = c.ChangePlaylist("add", id, "[1,2,3,2]", -1)
	if err != nil || !slices.Equal(lists[0].Tracks, c.paths[1:4]) {
		t.Fatal(lists, err)
	}
	if _, err = c.ChangePlaylist("create", "", "Other", 1); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		action       string
		from, target int
		want         []int
	}{
		{"after", 1, 3, []int{2, 3, 1}},
		{"before", 1, 2, []int{1, 2, 3}},
		{"before", 1, 3, []int{2, 1, 3}},
		{"before", 3, 1, []int{2, 3, 1}},
	} {
		if _, err = c.ChangePlaylist(step.action, id, c.paths[step.target], step.from); err != nil {
			t.Fatal(err)
		}
		saved, err := Playlists()
		if err != nil || len(saved[0].Tracks) != 3 || saved[1].Tracks[0] != c.paths[1] {
			t.Fatal(saved, err)
		}
		for i, n := range step.want {
			if saved[0].Tracks[i] != c.paths[n] {
				t.Fatal(step, saved)
			}
		}
	}
	if _, err = c.ChangePlaylist("before", id, c.paths[4], 1); err == nil {
		t.Fatal("unknown target")
	}
	if _, err = c.ChangePlaylist("after", id, c.paths[1], 4); err == nil {
		t.Fatal("unknown source")
	}
}

func TestSpotifyLink(t *testing.T) {
	prefs := testPreferences(t)
	root := t.TempDir()
	sampleTrack(t, filepath.Join(root, "a.mp3"))
	c, err := ScanCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	lists, err := c.ChangePlaylist("create", "", "Mix", 1)
	if err != nil {
		t.Fatal(err)
	}
	id := lists[0].ID
	if lists[0].SpotifyURL != "" {
		t.Fatal("new playlist is linked")
	}
	if _, err = c.ChangePlaylist("create", "", "Other", -1); err != nil {
		t.Fatal(err)
	}
	const first = "https://open.spotify.com/playlist/37i9dQZF1DXcBWIGoYBM5M?si=sample"
	const second = "https://open.spotify.com/intl-hu/playlist/0123456789ABCDEFGHIJKL/"
	if _, err = c.ChangePlaylist("spotify", id, " "+first+" ", -1); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"", "https://open.spotify.com/playlist/bad", "http://open.spotify.com/playlist/37i9dQZF1DXcBWIGoYBM5M", "https://open.spotify.com/track/37i9dQZF1DXcBWIGoYBM5M", "https://open.spotify.com.example.org/playlist/37i9dQZF1DXcBWIGoYBM5M"} {
		if _, err = c.ChangePlaylist("spotify", id, value, -1); err == nil {
			t.Fatal(value)
		}
	}
	check := func(want string) {
		t.Helper()
		saved, err := Playlists()
		if err != nil || len(saved) != 2 || saved[0].SpotifyURL != want || saved[1].SpotifyURL != "" || len(saved[0].Tracks) != 1 || saved[0].Tracks[0] != c.paths[1] {
			t.Fatal(saved, err)
		}
	}
	check(first)
	if _, err = c.ChangePlaylist("spotify", id, second, -1); err != nil {
		t.Fatal(err)
	}
	if _, err = c.ChangePlaylist("rename", id, "New", -1); err != nil {
		t.Fatal(err)
	}
	prefs.Home = t.TempDir()
	if err = SavePreferences(prefs); err != nil {
		t.Fatal(err)
	}
	check(second)
	if _, err = c.ChangePlaylist("unlinkSpotify", id, "", -1); err != nil {
		t.Fatal(err)
	}
	check("")
}

func TestMixedPlaylistOrder(t *testing.T) {
	testPreferences(t)
	root := t.TempDir()
	sampleTrack(t, filepath.Join(root, "a.mp3"))
	sampleTrack(t, filepath.Join(root, "b.mp3"))
	c, err := ScanCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	lists, err := c.ChangePlaylist("create", "", "Mix", 1)
	if err != nil {
		t.Fatal(err)
	}
	id := lists[0].ID
	if _, err = c.ChangePlaylist("add", id, "[2]", -1); err != nil {
		t.Fatal(err)
	}
	if _, err = c.ChangePlaylist("spotify", id, "https://open.spotify.com/playlist/0123456789ABCDEFGHIJKL?si=test", -1); err != nil {
		t.Fatal(err)
	}
	order := []string{"spotify:A:1", c.paths[2], "spotify:A:2", c.paths[1]}
	data, _ := json.Marshal(order)
	if _, err = c.ChangePlaylist("order", id, string(data), -1); err != nil {
		t.Fatal(err)
	}
	if _, err = c.ChangePlaylist("order", id, "[]", -1); err == nil {
		t.Fatal("lost local references")
	}
	saved, err := Playlists()
	if err != nil || !slices.Equal(saved[0].Order, order) || saved[0].Tracks[0] != c.paths[2] {
		t.Fatal(saved, err)
	}
	if _, err = c.ChangePlaylist("remove", id, c.paths[2], -1); err != nil {
		t.Fatal(err)
	}
	if err = relinkPlaylists(map[string]string{flagKey(c.paths[1]): "new.mp3"}); err != nil {
		t.Fatal(err)
	}
	saved, err = Playlists()
	if err != nil || !slices.Equal(saved[0].Order, []string{"spotify:A:1", "spotify:A:2", "new.mp3"}) {
		t.Fatal(saved, err)
	}
	saved, err = c.ChangePlaylist("unlinkSpotify", id, "", -1)
	if err != nil || len(saved[0].Order) != 0 || len(saved[0].Tracks) != 1 {
		t.Fatal(saved, err)
	}
}

func TestTrackPairing(t *testing.T) {
	testPreferences(t)
	root := t.TempDir()
	sampleTrack(t, filepath.Join(root, "a.mp3"))
	c, err := ScanCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	lists, err := c.ChangePlaylist("create", "", "Mix", 1)
	if err != nil {
		t.Fatal(err)
	}
	id := lists[0].ID
	change := func(action, value string) Playlist {
		t.Helper()
		lists, err := c.ChangePlaylist(action, id, value, -1)
		if err != nil {
			t.Fatal(err)
		}
		return lists[0]
	}
	change("spotify", "https://open.spotify.com/playlist/0123456789ABCDEFGHIJKL")
	const song = "spotify:A:1"
	data, _ := json.Marshal(map[string]any{"ID": song, "Paths": []string{c.paths[1]}})
	change("trackLinks", string(data))
	if _, err = c.ChangePlaylist("trackLinks", id, `{"ID":"spotify:b:1","Paths":["unknown"]}`, -1); err == nil {
		t.Fatal("accepted unknown track")
	}
	if err = relinkPlaylists(map[string]string{flagKey(c.paths[1]): "new.mp3"}); err != nil {
		t.Fatal(err)
	}
	saved, err := Playlists()
	if err != nil || !slices.Equal(saved[0].TrackLinks[song], []string{"new.mp3"}) {
		t.Fatal(saved, err)
	}
	change("trackLinks", `{"ID":"spotify:A:1","Paths":[]}`)
	saved, err = Playlists()
	if err != nil || saved[0].TrackLinks[song] == nil || len(saved[0].TrackLinks[song]) != 0 {
		t.Fatal(saved, err)
	}
	if change("unlinkSpotify", "").TrackLinks != nil {
		t.Fatal("stale pairing")
	}
}

func TestPlaylistSort(t *testing.T) {
	testPreferences(t)
	c := &Catalog{}
	lists, err := c.ChangePlaylist("create", "", "Sort", -1)
	if err != nil || lists[0].Sort != "filename" {
		t.Fatal(lists, err)
	}
	id := lists[0].ID
	if _, err = c.ChangePlaylist("sort", id, "spotify", -1); err == nil {
		t.Fatal("unlinked Spotify sort")
	}
	if _, err = c.ChangePlaylist("spotify", id, "https://open.spotify.com/playlist/0123456789ABCDEFGHIJKL", -1); err != nil {
		t.Fatal(err)
	}
	if _, err = c.ChangePlaylist("sort", id, "spotify", -1); err != nil {
		t.Fatal(err)
	}
	lists, err = Playlists()
	if err != nil || lists[0].Sort != "spotify" {
		t.Fatal(lists, err)
	}
	lists, err = c.ChangePlaylist("unlinkSpotify", id, "", -1)
	if err != nil || lists[0].Sort != "filename" {
		t.Fatal(lists, err)
	}
}
