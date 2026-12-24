package update

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCheck(t *testing.T) {
	for _, tc := range []struct{ current, want string }{
		{"0.1.1", "0.10.0"}, {"0.10.0", ""}, {"1.0.0", ""},
	} {
		pages := 0
		client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
			pages++
			if r.URL.Host != "api.github.com" || r.URL.Path != "/repos/szbaalint/itsMyMusic/releases" {
				t.Fatal(r.URL)
			}
			var items []release
			switch r.URL.Query().Get("page") {
			case "1":
				items = make([]release, 100)
				items[0] = release{Tag: "v0.9.9"}
				items[1] = release{Tag: "v2.0.0", Draft: true}
				items[2] = release{Tag: "3.0.0", Prerelease: true}
				items[3] = release{Tag: "v4.0.0-rc.1"}
			case "2":
				items = []release{{Tag: "v0.10.0-abcdef012345"}, {Tag: "0.1.2"}}
			default:
				t.Fatal(r.URL)
			}
			data, _ := json.Marshal(items)
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(data)))}, nil
		})}
		got, err := check(context.Background(), client, DefaultURL, tc.current)
		if err != nil || got.Version != tc.want || pages != 2 {
			t.Fatal(tc, got, err, pages)
		}
	}
}
func TestURL(t *testing.T) {
	if !ValidURL(DefaultURL + "/") {
		t.Fatal(DefaultURL)
	}
	for _, url := range []string{"http://github.com/x/y/releases", "https://github.com.example/x/y/releases", DefaultURL + "?x=1", DefaultURL + "/latest", "https://github.com/../x/releases"} {
		if ValidURL(url) {
			t.Error(url)
		}
	}
}
