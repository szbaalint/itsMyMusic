package spotify

import (
	"itsMyMusic/internal/language"

	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

const callbackHost = "127.0.0.1:43821"
const callbackPath = "/spotify/callback"
const Redirect = "http://" + callbackHost + callbackPath
const accounts = "https://accounts.spotify.com"

const defaultClientID = "17b6be8a0be746e7a36143af64f2e875"

var clientID = configuredClientID()

func configuredClientID() string {
	if id := strings.TrimSpace(os.Getenv("SPOTIFY_CLIENT_ID")); id != "" {
		return id
	}
	return defaultClientID
}

var ErrLogin = errors.New("A Spotify eléréséhez jelentkezz be a Beállításokban.")

type credentials struct {
	ClientID string
	Refresh  string
}
type Store interface {
	Load() (credentials, error)
	Save(credentials) error
	Clear() error
}
type Status struct {
	ClientID  string
	Connected bool
	Redirect  string
}
type Client struct {
	mu      sync.Mutex
	store   Store
	http    *http.Client
	access  string
	scopes  string
	expires time.Time
	cancel  context.CancelFunc
}

func New(store Store) *Client {
	return &Client{store: store, http: &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (c *Client) Status() (Status, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cred, err := c.store.Load()
	return Status{clientID, cred.ClientID == clientID && cred.Refresh != "", Redirect}, err
}

func (c *Client) Cancel() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cancel != nil {
		c.cancel()
	}
}

func (c *Client) Logout() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cancel != nil {
		c.cancel()
	}
	c.access = ""
	return c.store.Clear()
}

func nonce() (string, error) {
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf[:]), nil
}

func authorizeURL(state, verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	params := url.Values{
		"client_id":             {clientID},
		"response_type":         {"code"},
		"redirect_uri":          {Redirect},
		"state":                 {state},
		"code_challenge_method": {"S256"},
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(sum[:])},
		"scope":                 {"playlist-read-private playlist-read-collaborative streaming user-read-email user-read-private user-modify-playback-state"},
	}
	return accounts + "/authorize?" + params.Encode()
}

type response struct {
	code string
	err  error
}

func callback(state string, done chan<- response) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if r.Method != "GET" || r.Host != callbackHost || r.URL.Path != callbackPath || r.URL.Query().Get("state") != state {
			http.Error(w, language.Text("Invalid Spotify callback.", "Érvénytelen Spotify-visszahívás."), http.StatusBadRequest)
			return
		}
		answer := response{code: r.URL.Query().Get("code")}
		if answer.code == "" || r.URL.Query().Get("error") != "" {
			answer.err = errors.New("A Spotify-engedélyezés megszakadt.")
		}
		select {
		case done <- answer:
			fmt.Fprint(w, language.Text("itsMyMusic received the response. You can close this tab and check Settings for the result.", "A választ megkapta az itsMyMusic. Bezárhatod ezt a lapot, az eredményt a Beállításokban láthatod."))
		default:
			http.Error(w, language.Text("Request expired.", "Lejárt kérés."), http.StatusGone)
		}
	}
}

func (c *Client) Login(parent context.Context, open func(string) error) error {
	ctx, cancel := context.WithTimeout(parent, 3*time.Minute)
	c.mu.Lock()
	if c.cancel != nil {
		c.mu.Unlock()
		cancel()
		return errors.New("Már folyamatban van egy bejelentkezés.")
	}
	c.cancel = cancel
	c.mu.Unlock()
	defer func() { cancel(); c.mu.Lock(); c.cancel = nil; c.mu.Unlock() }()
	state, err := nonce()
	if err != nil {
		return err
	}
	verifier, err := nonce()
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp4", callbackHost)
	if err != nil {
		return fmt.Errorf("Nem nyitható meg a Spotify visszatérési címe (%s): %w", Redirect, err)
	}
	done := make(chan response, 1)
	server := &http.Server{Handler: callback(state, done), ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second}
	defer server.Close()
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			select {
			case done <- response{err: err}:
			default:
			}
		}
	}()
	if err = open(authorizeURL(state, verifier)); err != nil {
		return errors.New("Nem sikerült elindítani a böngészőt.")
	}
	select {
	case <-ctx.Done():
		return errors.New("A Spotify-bejelentkezés megszakadt vagy lejárt.")
	case result := <-done:
		if result.err != nil {
			return result.err
		}
		grant := url.Values{"grant_type": {"authorization_code"}, "client_id": {clientID}, "code": {result.code}, "redirect_uri": {Redirect}, "code_verifier": {verifier}}
		token, err := c.exchange(ctx, grant)
		if err != nil {
			return err
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return c.accept(credentials{ClientID: clientID}, token)
	}
}

type tokenResponse struct {
	Access  string `json:"access_token"`
	Scope   string `json:"scope"`
	Refresh string `json:"refresh_token"`
	Expires int    `json:"expires_in"`
}

func (c *Client) exchange(ctx context.Context, grant url.Values) (tokenResponse, error) {
	var tok tokenResponse
	req, err := http.NewRequestWithContext(ctx, "POST", accounts+"/api/token", strings.NewReader(grant.Encode()))
	if err != nil {
		return tok, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := c.http.Do(req)
	if err != nil {
		return tok, errors.New("A Spotify hitelesítési szolgáltatása nem érhető el.")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		var failure struct{ Error string }
		json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&failure)
		if failure.Error == "invalid_grant" {
			return tok, ErrLogin
		}
		return tok, fmt.Errorf("Spotify hitelesítési hiba (HTTP %d). Ellenőrizd a Client ID-t és a visszatérési címet.", res.StatusCode)
	}
	if json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(&tok) != nil || tok.Access == "" || tok.Expires <= 0 {
		return tok, errors.New("Hiányos Spotify-hitelesítési válasz.")
	}
	return tok, nil
}

func (c *Client) accept(cred credentials, tok tokenResponse) error {
	if tok.Refresh != "" {
		cred.Refresh = tok.Refresh
	}
	if cred.Refresh == "" {
		return ErrLogin
	}
	if tok.Refresh != "" {
		if err := c.store.Save(cred); err != nil {
			return err
		}
	}
	c.access = tok.Access
	c.scopes = tok.Scope
	c.expires = time.Now().Add(time.Duration(tok.Expires) * time.Second)
	return nil
}

func (c *Client) token(ctx context.Context, rejected string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.access != "" && c.access != rejected && time.Now().Add(30*time.Second).Before(c.expires) {
		return c.access, nil
	}
	cred, err := c.store.Load()
	if err != nil {
		return "", err
	}
	if cred.ClientID != clientID || cred.Refresh == "" {
		return "", ErrLogin
	}
	tok, err := c.exchange(ctx, url.Values{"client_id": {clientID}, "grant_type": {"refresh_token"}, "refresh_token": {cred.Refresh}})
	if err != nil {
		if errors.Is(err, ErrLogin) {
			c.access = ""
			if clearErr := c.store.Clear(); clearErr != nil {
				return "", clearErr
			}
		}
		return "", err
	}
	if err = c.accept(cred, tok); err != nil {
		return "", err
	}
	return c.access, nil
}

// Only short-lived access tokens are passed to the official Web Playback SDK.
func (c *Client) PlaybackToken(ctx context.Context) (string, error) {
	token, err := c.token(ctx, "")
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if token != c.access {
		return "", ErrLogin
	}
	if c.scopes != "" {
		for _, scope := range []string{"streaming", "user-modify-playback-state"} {
			if !strings.Contains(" "+c.scopes+" ", " "+scope+" ") {
				return "", errors.New("A lejátszáshoz jelentkezz ki, majd kapcsold össze újra a Spotify-fiókodat a Beállításokban.")
			}
		}
	}
	return token, nil
}
