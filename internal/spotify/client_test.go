package spotify

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

type memoryStore struct{ credentials }

func (m *memoryStore) Load() (credentials, error) { return m.credentials, nil }

func (m *memoryStore) Save(v credentials) error { m.credentials = v; return nil }

func (m *memoryStore) Clear() error { m.credentials = credentials{}; return nil }

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func reply(code int, body string) (*http.Response, error) {
	return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
}

const testID = "test-client-id"
const playlist = "0123456789ABCDEFGHIJKL"

func init() { clientID = testID }

func TestPKCEFlow(t *testing.T) {
	store := &memoryStore{}
	c := New(store)
	var challenge string
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != accounts+"/api/token" || r.Method != "POST" {
			t.Fatal(r.URL)
		}
		verifier := r.FormValue("code_verifier")
		digest := sha256.Sum256([]byte(verifier))
		if len(verifier) < 43 || base64.RawURLEncoding.EncodeToString(digest[:]) != challenge || r.FormValue("code") != "one-time" || r.FormValue("redirect_uri") != Redirect || r.FormValue("client_id") != testID || r.FormValue("client_secret") != "" {
			t.Fatal("invalid grant")
		}
		return reply(200, `{"access_token":"access","refresh_token":"refresh","expires_in":3600}`)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	err := c.Login(ctx, func(link string) error {
		u, err := url.Parse(link)
		if err != nil {
			return err
		}
		q := u.Query()
		if q.Get("code_challenge_method") != "S256" || q.Get("state") == "" || q.Get("response_type") != "code" || q.Get("redirect_uri") != Redirect || q.Get("client_id") != testID {
			t.Fatal("invalid authorization URL")
		}
		challenge = q.Get("code_challenge")
		for _, state := range []string{"wrong", q.Get("state")} {
			res, err := http.Get(Redirect + "?code=one-time&state=" + state)
			if err != nil {
				return err
			}
			res.Body.Close()
			if (state == "wrong") != (res.StatusCode == 400) {
				t.Fatal(res.StatusCode)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	status, err := c.Status()
	if err != nil || !status.Connected || store.Refresh != "refresh" || status.ClientID != testID {
		t.Fatal(status, err)
	}
	if err = c.Logout(); err != nil {
		t.Fatal(err)
	}
	if _, err = c.Tracks(ctx, playlist); !errors.Is(err, ErrLogin) {
		t.Fatal(err)
	}
}

func TestRefusal(t *testing.T) {
	done := make(chan response, 1)
	callback("ok", done)(httptest.NewRecorder(), httptest.NewRequest("GET", Redirect+"?error=access_denied&state=ok", nil))
	select {
	case answer := <-done:
		if answer.err == nil {
			t.Fatal("refusal accepted")
		}
	default:
		t.Fatal("missing response")
	}
}

func TestPagedTracksAndRefresh(t *testing.T) {
	store := &memoryStore{credentials{testID, "old"}}
	c := New(store)
	c.access = "expired"
	c.expires = time.Now().Add(time.Hour)
	calls := 0
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Host == "accounts.spotify.com" {
			if r.FormValue("refresh_token") != "old" || r.FormValue("grant_type") != "refresh_token" {
				t.Fatal("invalid refresh")
			}
			return reply(200, `{"access_token":"valid","refresh_token":"rotated","expires_in":3600}`)
		}
		if r.URL.Host != "api.spotify.com" || !strings.HasSuffix(r.URL.Path, "/items") {
			t.Fatal(r.URL)
		}
		if r.Header.Get("Authorization") == "Bearer expired" {
			return reply(401, "")
		}
		if r.Header.Get("Authorization") != "Bearer valid" {
			t.Fatal("missing token")
		}
		switch r.URL.Query().Get("offset") {
		case "0":
			return reply(200, `{"items":[{"item":{"id":"a","name":"First","artists":[{"name":"A"},{"name":"B"}],"album":{"name":"Mix"},"duration_ms":181900}},{"item":null}],"next":"https://other.invalid","total":3}`)
		case "2":
			return reply(200, `{"items":[{"track":{"id":"a","name":"First"}}],"total":3}`)
		}
		t.Fatal("wrong offset")
		return nil, nil
	})
	tracks, err := c.Tracks(context.Background(), playlist)
	if err != nil || len(tracks) != 3 || tracks[0].Artist != "A, B" || tracks[0].Length != "3:01" || tracks[0].Album != "Mix" || tracks[2].ID == tracks[0].ID || store.Refresh != "rotated" || calls != 4 {
		t.Fatal(tracks, err, calls)
	}
}

func TestInvalidGrantAndAccessDenied(t *testing.T) {
	store := &memoryStore{credentials{testID, "old"}}
	c := New(store)
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) { return reply(400, `{"error":"invalid_grant"}`) })
	if _, err := c.Tracks(context.Background(), playlist); !errors.Is(err, ErrLogin) || store.Refresh != "" {
		t.Fatal(err)
	}
	c.access = "valid"
	c.expires = time.Now().Add(time.Hour)
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) { return reply(403, "") })
	if _, err := c.Tracks(context.Background(), playlist); err == nil || !strings.Contains(err.Error(), "403") {
		t.Fatal(err)
	}
}

func TestConfiguredClientID(t *testing.T) {
	c := New(&memoryStore{credentials{"other", "old"}})
	status, err := c.Status()
	if err != nil || status.Connected || status.ClientID != testID {
		t.Fatal(status, err)
	}
	if _, err = c.token(context.Background(), ""); !errors.Is(err, ErrLogin) {
		t.Fatal(err)
	}
}

func TestClientIDOverride(t *testing.T) {
	t.Setenv("SPOTIFY_CLIENT_ID", "  ")
	if configuredClientID() != defaultClientID {
		t.Fatal("expected built-in client ID")
	}
	t.Setenv("SPOTIFY_CLIENT_ID", " custom ")
	if configuredClientID() != "custom" {
		t.Fatal("expected custom client ID")
	}
}
