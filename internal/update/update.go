package update

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"time"
)

const DefaultURL = "https://github.com/szbaalint/itsMyMusic/releases"

var releasesURL = regexp.MustCompile(`^https://github\.com/([a-zA-Z0-9-]+/[a-zA-Z0-9_-][a-zA-Z0-9_.-]*)/releases/?$`)
var tag = regexp.MustCompile(`^v?([0-9]+\.[0-9]+\.[0-9]+)(?:-[a-fA-F0-9]{12})?$`)

func ValidURL(url string) bool { return releasesURL.MatchString(url) }

type release struct {
	Tag        string `json:"tag_name"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
}

func version(s string) []int {
	var major, minor, patch int
	if _, err := fmt.Sscanf(s, "%d.%d.%d", &major, &minor, &patch); err != nil {
		return nil
	}
	return []int{major, minor, patch}
}

func Check(ctx context.Context, address, current string) (string, error) {
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return check(ctx, client, address, current)
}

func check(ctx context.Context, client *http.Client, address, current string) (string, error) {
	match := releasesURL.FindStringSubmatch(address)
	best := version(current)
	if match == nil || best == nil {
		return "", fmt.Errorf("Érvénytelen frissítési cím vagy verzió")
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	latest := ""
	for page := 1; ; page++ {
		endpoint := "https://api.github.com/repos/" + match[1] + "/releases?per_page=100&page=" + strconv.Itoa(page)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return "", err
		}
		req.Header.Set("Accept", "application/vnd.github+json")
		resp, err := client.Do(req)
		if err != nil {
			return "", err
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return "", fmt.Errorf("GitHub API: %s", resp.Status)
		}
		var releases []release
		err = json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(&releases)
		resp.Body.Close()
		if err != nil {
			return "", err
		}
		for _, r := range releases {
			if r.Draft || r.Prerelease {
				continue
			}
			m := tag.FindStringSubmatch(r.Tag)
			if m == nil {
				continue
			}
			if candidate := version(m[1]); slices.Compare(candidate, best) > 0 {
				best, latest = candidate, m[1]
			}
		}
		if len(releases) < 100 {
			return latest, nil
		}
	}
}
