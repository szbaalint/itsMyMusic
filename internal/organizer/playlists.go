package organizer

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
)

type Playlist struct {
	ID         string
	Name       string
	Modified   int64
	Tracks     []string
	SpotifyURL string
	Sort       string
	Order      []string
	TrackLinks map[string][]string `json:",omitempty"`
}

var playlistPath = regexp.MustCompile(`^/(?:intl-[a-zA-Z]{2}/)?playlist/[a-zA-Z0-9]{22}/?$`)

// Validate the shared URL locally. The playlist's visibility is not encoded in it.
func validSpotifyURL(value string) bool {
	u, err := url.Parse(value)
	return err == nil && u.Scheme == "https" && strings.EqualFold(u.Host, "open.spotify.com") &&
		u.User == nil && playlistPath.MatchString(u.EscapedPath()) && strings.IndexFunc(value, unicode.IsSpace) < 0
}

func Playlists() ([]Playlist, error) {
	home, err := activeHome()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(home, "playlists.json"))
	lists := []Playlist{}
	if os.IsNotExist(err) {
		return lists, nil
	}
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(data, &lists); err != nil {
		return nil, err
	}
	if lists == nil {
		return nil, fmt.Errorf("A lejátszási listák fájlja érvénytelen")
	}
	for i := range lists {
		if lists[i].Sort == "" {
			lists[i].Sort = "filename"
		}
	}
	return lists, nil
}

func savePlaylists(lists []Playlist) error {
	home, err := activeHome()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(lists, "", "  ")
	if err != nil {
		return err
	}
	return writeConfig(filepath.Join(home, "playlists.json"), data)
}

// Only add tracks resolved by the current catalog. A saved path is a reference,
// never a request to modify the file it points to.
func (c *Catalog) ChangePlaylist(action, id, value string, trackID int) ([]Playlist, error) {
	lists, err := Playlists()
	if err != nil {
		return nil, err
	}
	index := -1
	for i, list := range lists {
		if list.ID == id {
			index = i
			break
		}
	}
	if action != "create" && index < 0 {
		return nil, fmt.Errorf("A lista már nem létezik")
	}
	if action == "create" || action == "rename" {
		value = strings.TrimSpace(value)
		if value == "" || strings.IndexFunc(value, unicode.IsControl) >= 0 {
			return nil, fmt.Errorf("Adj meg egy érvényes listanevet")
		}
		for i, list := range lists {
			if (action == "create" || index != i) && strings.EqualFold(list.Name, value) {
				return nil, fmt.Errorf("Már létezik ilyen nevű lista")
			}
		}
	}
	var track string
	if action == "before" || action == "after" || (action == "create" && trackID >= 0) {
		if track, err = c.trackPath(trackID); err != nil {
			return nil, err
		}
	}
	now := time.Now().UnixMilli()
	switch action {
	case "create":
		var key [16]byte
		if _, err = rand.Read(key[:]); err != nil {
			return nil, err
		}
		tracks := []string{}
		if track != "" {
			tracks = append(tracks, track)
		}
		lists = append(lists, Playlist{Sort: "filename", ID: fmt.Sprintf("%x", key), Name: value, Modified: now, Tracks: tracks})
	case "spotify":
		value = strings.TrimSpace(value)
		if !validSpotifyURL(value) {
			return nil, fmt.Errorf("Illeszd be a Spotify-lista teljes megosztási linkjét (https://open.spotify.com/playlist/…)")
		}
		if lists[index].SpotifyURL == value {
			return lists, nil
		}
		if SpotifyPlaylistID(lists[index].SpotifyURL) != SpotifyPlaylistID(value) {
			lists[index].Order = nil
			lists[index].TrackLinks = nil
		}
		lists[index].SpotifyURL = value
	case "sort":
		if value != "filename" && !(value == "spotify" && lists[index].SpotifyURL != "") {
			return nil, fmt.Errorf("Érvénytelen rendezési mód")
		}
		lists[index].Sort = value
	case "unlinkSpotify":
		if lists[index].Sort == "spotify" {
			lists[index].Sort = "filename"
		}
		lists[index].SpotifyURL = ""
		lists[index].Order = nil
		lists[index].TrackLinks = nil
	case "trackLinks":
		if err = lists[index].setTrackLinks(value); err != nil {
			return nil, err
		}
	case "order":
		if err = lists[index].reorder(value); err != nil {
			return nil, err
		}
		lists[index].Sort = "manual"
	case "rename":
		lists[index].Name = value
	case "delete":
		lists = append(lists[:index], lists[index+1:]...)
	case "add":
		if err = c.addTracks(&lists[index], value); err != nil {
			return nil, err
		}
	case "before", "after":
		tracks := lists[index].Tracks
		from, to := -1, -1
		for i, path := range tracks {
			if strings.EqualFold(path, track) {
				from = i
			}
			if strings.EqualFold(path, value) {
				to = i
			}
		}
		if from < 0 || to < 0 {
			return nil, fmt.Errorf("A szám már nincs a listán")
		}
		if action == "after" {
			to++
		}
		if from < to {
			to--
		}
		if from == to {
			return lists, nil
		}
		original := tracks[from]
		if from < to {
			copy(tracks[from:to], tracks[from+1:to+1])
		} else {
			copy(tracks[to+1:from+1], tracks[to:from])
		}
		tracks[to] = original
		lists[index].Sort = "manual"
	case "remove":
		tracks := lists[index].Tracks
		found := false
		for i, path := range tracks {
			if strings.EqualFold(path, value) {
				lists[index].Tracks = append(tracks[:i], tracks[i+1:]...)
				for j, k := range lists[index].Order {
					if strings.EqualFold(k, path) {
						lists[index].Order = append(lists[index].Order[:j], lists[index].Order[j+1:]...)
						break
					}
				}
				for id, paths := range lists[index].TrackLinks {
					for k, p := range paths {
						if strings.EqualFold(p, path) {
							lists[index].TrackLinks[id] = append(paths[:k], paths[k+1:]...)
							break
						}
					}
				}
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("A szám már nincs a listán")
		}
	default:
		return nil, fmt.Errorf("Ismeretlen listaművelet")
	}
	if action != "delete" && action != "create" {
		lists[index].Modified = now
	}
	if err = savePlaylists(lists); err != nil {
		return nil, err
	}
	return lists, nil
}

func (c *Catalog) trackPath(id int) (string, error) {
	if c == nil || id < 0 || id >= len(c.paths) || !c.Library.Entries[id].Audio {
		return "", fmt.Errorf("Nem támogatott zenefájl")
	}
	return c.paths[id], nil
}

// The value is a JSON array of catalog IDs. Tracks already on the list are skipped.
func (c *Catalog) addTracks(list *Playlist, value string) error {
	var ids []int
	if err := json.Unmarshal([]byte(value), &ids); err != nil {
		return fmt.Errorf("Nem támogatott zenefájl")
	}
	seen := map[string]bool{}
	for _, path := range list.Tracks {
		seen[flagKey(path)] = true
	}
	added := false
	for _, id := range ids {
		path, err := c.trackPath(id)
		if err != nil {
			return err
		}
		if key := flagKey(path); !seen[key] {
			seen[key] = true
			list.Tracks = append(list.Tracks, path)
			added = true
		}
	}
	if !added {
		return fmt.Errorf("Minden kiválasztott szám már szerepel ezen a listán")
	}
	return nil
}

func relinkPlaylists(moved map[string]string) error {
	if len(moved) == 0 {
		return nil
	}
	lists, err := Playlists()
	if err != nil {
		return err
	}
	changed := false
	// Multiple old paths can now refer to one retained file. Keep its
	// first position in each list and only one explicit pairing.
	for i := range lists {
		list := &lists[i]
		updated := false
		relink := func(paths []string, seen map[string]bool) []string {
			out := paths[:0]
			for _, path := range paths {
				if target, ok := moved[flagKey(path)]; ok {
					updated = true
					if seen[target] {
						continue
					}
					seen[target] = true
					path = target
				}
				out = append(out, path)
			}
			return out
		}
		list.Tracks = relink(list.Tracks, map[string]bool{})
		list.Order = relink(list.Order, map[string]bool{})
		linked := map[string]bool{}
		ids := make([]string, 0, len(list.TrackLinks))
		for id := range list.TrackLinks {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		for _, id := range ids {
			list.TrackLinks[id] = relink(list.TrackLinks[id], linked)
		}
		if updated {
			list.Modified = time.Now().UnixMilli()
			changed = true
		}
	}
	if !changed {
		return nil
	}
	return savePlaylists(lists)
}
