package update

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestInstall(t *testing.T) {
	const name = "itsMyMusic-1.2.3-Setup.exe"
	const data = "test payload"
	digest := fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(data)))
	for _, tc := range []struct {
		name, body, digest string
		status             int
		launch, success    bool
	}{
		{"success", data, digest, 200, true, true},
		{"cancelled", data, digest, 200, true, false},
		{"truncated", "test", digest, 200, false, false},
		{"oversized", data + "!", digest, 200, false, false},
		{"corrupt", strings.ToUpper(data), digest, 200, false, false},
		{"missing digest", data, "", 200, false, false},
		{"missing installer", data, digest, 404, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			temp := t.TempDir()
			t.Setenv("TMPDIR", temp)
			t.Setenv("TMP", temp)
			r := release{Version: "1.2.3", Tag: "v1.2.3-012345abcdef", Assets: []asset{{Name: "itsMyMusic-portable.exe"}, {Name: name, Size: int64(len(data)), Digest: tc.digest}}}
			client := &http.Client{Transport: transport(func(req *http.Request) (*http.Response, error) {
				if req.URL.String() != DefaultURL+"/download/"+r.Tag+"/"+name {
					t.Fatal(req.URL)
				}
				return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			})}
			launched := false
			err := install(context.Background(), client, DefaultURL+"/", r, func(path string) error {
				launched = true
				b, err := os.ReadFile(path)
				if err != nil || string(b) != data {
					t.Fatal(err, string(b))
				}
				if !tc.success {
					return errors.New("cancelled")
				}
				return nil
			})
			if launched != tc.launch || (err == nil) != tc.success {
				t.Fatal(launched, err)
			}
			if files, err := os.ReadDir(temp); err != nil || (!tc.success && len(files) != 0) {
				t.Fatal(files, err)
			}
		})
	}
}

func TestRedirect(t *testing.T) {
	for _, url := range []string{"http://github.com/x", "https://github.com.example/x", "https://example.org/x"} {
		req, _ := http.NewRequest("GET", url, nil)
		if githubRedirect(req, nil) == nil {
			t.Error(url)
		}
	}
}
