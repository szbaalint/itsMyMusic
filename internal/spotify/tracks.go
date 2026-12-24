package spotify

import (
	"itsMyMusic/internal/language"

	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

type Track struct {
	ID, Artist, Title, Album, Length string
}
type song struct {
	ID, URI, Name string
	Duration      int `json:"duration_ms"`
	Artists       []struct{ Name string }
	Album         struct{ Name string }
}
type page struct {
	Items []struct{ Item, Track *song }
	Next  string
	Total int
}

var idPattern = regexp.MustCompile("^[A-Za-z0-9]{22}$")
var notFound = errors.New("A Spotify-lista nem található vagy nem hozzáférhető (404).")

func (c *Client) fetch(ctx context.Context, endpoint string) (page, error) {
	var p page
	rejected := ""
	for range 2 {
		token, err := c.token(ctx, rejected)
		if err != nil {
			return p, err
		}
		req, err := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
		if err != nil {
			return p, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := c.http.Do(req)
		if err != nil {
			return p, errors.New("A Spotify nem érhető el. Ellenőrizd a hálózati kapcsolatot.")
		}
		if res.StatusCode == 401 {
			res.Body.Close()
			rejected = token
			continue
		}
		defer res.Body.Close()
		switch res.StatusCode {
		case 200:
			if json.NewDecoder(io.LimitReader(res.Body, 16<<20)).Decode(&p) != nil || p.Items == nil {
				return page{}, errors.New("Hibás Spotify-listaválasz.")
			}
			return p, nil
		case 403:
			return p, errors.New("A Spotify megtagadta a lista elérését (403). Ellenőrizd a fejlesztői alkalmazás jogosultságait és a lista tulajdonosát.")
		case 404:
			return p, notFound
		case 429:
			return p, errors.New("A Spotify átmenetileg korlátozta a lekéréseket. Próbáld újra később.")
		default:
			return p, fmt.Errorf("Spotify-lista betöltési hiba (HTTP %d).", res.StatusCode)
		}
	}
	return p, ErrLogin
}

// Build each request on the trusted API origin, never forward a bearer to a next URL.
func (c *Client) Tracks(parent context.Context, id string) ([]Track, error) {
	if !idPattern.MatchString(id) {
		return nil, errors.New("Érvénytelen Spotify-listaazonosító.")
	}
	ctx, cancel := context.WithTimeout(parent, 2*time.Minute)
	defer cancel()
	tracks := []Track{}
	seen := map[string]int{}
	resource := "items"
	for {
		offset := len(tracks)
		endpoint := fmt.Sprintf("https://api.spotify.com/v1/playlists/%s/%s?limit=50&offset=%d", id, resource, offset)
		p, err := c.fetch(ctx, endpoint)
		if offset == 0 && resource == "items" && errors.Is(err, notFound) {
			resource = "tracks"
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, row := range p.Items {
			s := row.Item
			if s == nil {
				s = row.Track
			}
			if s == nil {
				s = &song{Name: language.Text("Unavailable Spotify track", "Nem elérhető Spotify-szám")}
			}
			artists := []string{}
			for _, a := range s.Artists {
				artists = append(artists, a.Name)
			}
			key := s.ID
			if key == "" {
				key = s.URI
			}
			if key == "" {
				key = "unavailable"
			}
			seen[key]++
			track := Track{ID: fmt.Sprintf("spotify:%s:%d", key, seen[key]), Artist: strings.Join(artists, ", "), Title: s.Name, Album: s.Album.Name}
			if s.Duration > 0 {
				seconds := s.Duration / 1000
				track.Length = fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
			}
			tracks = append(tracks, track)
		}
		if p.Next == "" && len(tracks) >= p.Total {
			return tracks, nil
		}
		if len(p.Items) == 0 {
			return nil, errors.New("A Spotify nem küldte vissza a teljes listát.")
		}
	}
}
