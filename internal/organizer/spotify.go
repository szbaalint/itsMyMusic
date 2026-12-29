package organizer

import (
	"encoding/json"
	"errors"
	"net/url"
	"path"
	"strings"
)

func SpotifyPlaylistID(link string) string {
	if !validSpotifyURL(link) {
		return ""
	}
	u, _ := url.Parse(link)
	return path.Base(u.Path)
}

// Keep all local references (even unavailable ones). Remote IDs are inert
// ordering keys and must never be treated as filesystem paths.
func (list *Playlist) reorder(value string) error {
	var order []string
	invalid := errors.New("A lista megváltozott. Nyisd meg újra a rendezéshez.")
	if json.Unmarshal([]byte(value), &order) != nil || order == nil {
		return invalid
	}
	local := map[string]string{}
	for _, track := range list.Tracks {
		local[flagKey(track)] = track
	}
	tracks := []string{}
	seen := map[string]bool{}
	for i, key := range order {
		if strings.HasPrefix(key, "spotify:") {
			if list.SpotifyURL == "" || seen[key] {
				return invalid
			}
			seen[key] = true
			continue
		}
		original, ok := local[flagKey(key)]
		if !ok {
			return invalid
		}
		delete(local, flagKey(key))
		order[i] = original
		tracks = append(tracks, original)
	}
	if len(local) != 0 {
		return invalid
	}
	list.Tracks = tracks
	if list.SpotifyURL != "" {
		list.Order = order
	}
	return nil
}

// An explicit empty selection prevents automatic pairing on the next load.
func (list *Playlist) setTrackLinks(value string) error {
	var update struct {
		ID    string
		Paths []string
	}
	invalid := errors.New("Érvénytelen párosítás vagy megváltozott lista.")
	if list.SpotifyURL == "" || json.Unmarshal([]byte(value), &update) != nil || !strings.HasPrefix(update.ID, "spotify:") || update.Paths == nil {
		return invalid
	}
	available := map[string]string{}
	for _, p := range list.Tracks {
		available[flagKey(p)] = p
	}
	for id, paths := range list.TrackLinks {
		if id != update.ID {
			for _, p := range paths {
				delete(available, flagKey(p))
			}
		}
	}
	for j, p := range update.Paths {
		path, ok := available[flagKey(p)]
		if !ok {
			return invalid
		}
		update.Paths[j] = path
		delete(available, flagKey(p))
	}
	if list.TrackLinks == nil {
		list.TrackLinks = map[string][]string{}
	}
	list.TrackLinks[update.ID] = update.Paths
	return nil
}
