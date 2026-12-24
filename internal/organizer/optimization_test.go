package organizer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"itsMyMusic/internal/metadata"
)

func TestOptionalTrackNumber(t *testing.T) {
	got, reason := targetName(metadata.Tags{Artist: "Zyce", Album: "Album", Year: "2017", Title: "Spirits"}, ".mp3")
	if reason != "" || got != filepath.Join("Zyce", "Album (2017)", "Zyce - Spirits.mp3") {
		t.Fatal(got, reason)
	}
}

func TestCleanupAfterMove(t *testing.T) {
	for _, keep := range []string{"", ".hidden", "subfolder"} {
		t.Run("keep_"+keep, func(t *testing.T) {
			root := t.TempDir()
			from := filepath.Join(root, "Old")
			if err := os.Mkdir(from, 0700); err != nil {
				t.Fatal(err)
			}
			sampleTrack(t, filepath.Join(from, "music.mp3"))
			c, err := ScanCatalog(root)
			if err != nil {
				t.Fatal(err)
			}
			p, err := c.PlanFolders([]int{1})
			if err != nil || p.Count != 1 {
				t.Fatal(err, p)
			}
			// New entries after preview must survive cleanup.
			if keep == "subfolder" {
				err = os.Mkdir(filepath.Join(from, keep), 0700)
			} else if keep != "" {
				err = os.WriteFile(filepath.Join(from, keep), nil, 0600)
			}
			if err != nil {
				t.Fatal(err)
			}
			r := p.Apply()
			if r.Moved != 1 || r.Error != "" || r.Warning != "" || r.Folder != filepath.Join("VA", "[ABC] Album (2023)") {
				t.Fatal(r)
			}
			if keep == "" {
				if _, err := os.Stat(from); !os.IsNotExist(err) {
					t.Fatal("empty folder left behind", err)
				}
			} else if _, err := os.Stat(filepath.Join(from, keep)); err != nil {
				t.Fatal(err)
			}
		})
	}
	root := t.TempDir()
	if warning := removeEmptySources(root, map[string]bool{".": true}); warning != "" {
		t.Fatal(warning)
	}
	if _, err := os.Stat(root); err != nil {
		t.Fatal(err)
	}
}

func TestDownloadBatch(t *testing.T) {
	var active, peak atomic.Int32
	ready := make(chan struct{})
	var done int
	results := downloadBatch([]int{1, 2, 3, 4, 5, 6, 7}, 4, func(id int) (string, error) {
		n := active.Add(1)
		defer active.Add(-1)
		for old := peak.Load(); n > old; old = peak.Load() {
			if peak.CompareAndSwap(old, n) {
				if n == 4 {
					close(ready)
				}
				break
			}
		}
		select {
		case <-ready:
		case <-time.After(2 * time.Second):
			t.Error("not enough concurrent downloads")
		}
		if id == 3 {
			return "", errors.New("offline")
		}
		return local, nil
	}, func(i int) {
		done++
		if i != done {
			t.Error(i, done)
		}
	})
	if peak.Load() != 4 || done != 7 {
		t.Fatal(peak.Load(), done)
	}
	seen := map[int]bool{}
	for _, r := range results {
		if seen[r.ID] || (r.ID == 3) != (r.Error != "") {
			t.Fatal(r)
		}
		seen[r.ID] = true
	}
}

func TestCancelledDownload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "track.mp3")
	if err := os.WriteFile(path, make([]byte, 1<<20), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	started := 0
	results := downloadBatch([]int{1, 2, 3}, 1, func(id int) (string, error) {
		if ctx.Err() == nil {
			started++
		}
		f, err := os.Open(path)
		if err != nil {
			return "", err
		}
		defer f.Close()
		if id == 2 {
			cancel()
		}
		if err = readEntireFile(ctx, f, 1<<20); err != nil {
			return "", err
		}
		return local, nil
	}, func(int) {})
	if started != 2 || len(results) != 3 {
		t.Fatal(started, results)
	}
	for _, r := range results {
		if r.Cancelled != (r.ID > 1) || (r.Availability == local) != (r.ID == 1) {
			t.Fatal(r)
		}
	}
}
