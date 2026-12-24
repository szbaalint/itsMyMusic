package organizer

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"itsMyMusic/internal/applog"
	"itsMyMusic/internal/metadata"
)

type SaveResult struct {
	Saved    int
	Failures []string
}

func (c *Catalog) SaveTags(rows []TagReview) SaveResult {
	return c.SaveTagsWithProgress(rows, nil)
}

// Only the coordinator reports progress. Never edit two links to the same file concurrently.
func (c *Catalog) SaveTagsWithProgress(rows []TagReview, progress func(int, int)) SaveResult {
	start := time.Now()
	result := SaveResult{Failures: []string{}}
	jobs := make(chan int, len(rows))
	for i, row := range rows {
		if row.Warning == "" && len(row.Suggestions) > 0 {
			jobs <- i
		}
	}
	close(jobs)
	total := len(jobs)
	applog.Info.Printf("Címkementés: %d fájl", total)
	if progress != nil {
		progress(0, total)
	}
	completed := make(chan error)
	var mu sync.Mutex
	var active [2]os.FileInfo
	for worker := range min(len(active), total) {
		go func() {
			for i := range jobs {
				row := rows[i]
				path := c.paths[row.ID]
				started := time.Now()
				mu.Lock()
				other := active[1-worker]
				duplicate := other != nil && row.original != nil && os.SameFile(other, row.original)
				if !duplicate {
					active[worker] = row.original
				}
				mu.Unlock()
				var err error
				if duplicate {
					err = fmt.Errorf("Ugyanez a fájl másik néven már szerkesztés alatt áll")
				} else {
					err = c.saveTags(row)
					mu.Lock()
					active[worker] = nil
					mu.Unlock()
				}
				if err != nil {
					applog.Error.Printf("Címkementés %q (%s): %v", path, time.Since(started), err)
					err = fmt.Errorf("%s: %w", c.Library.Entries[row.ID].Name, err)
				} else {
					applog.Info.Printf("Mentve: %q (%s)", path, time.Since(started))
				}
				completed <- err
			}
		}()
	}
	for done := 1; done <= total; done++ {
		if err := <-completed; err != nil {
			result.Failures = append(result.Failures, err.Error())
		} else {
			result.Saved++
		}
		if progress != nil {
			progress(done, total)
		}
	}
	applog.Info.Printf("Címkementés vége: %d sikeres, %d hiba (%s)", result.Saved, len(result.Failures), time.Since(start))
	return result
}

func (c *Catalog) saveTags(row TagReview) error {
	path := c.paths[row.ID]

	rel, err := filepath.Rel(c.Library.Root, path)
	if err != nil {
		return err
	}
	unchanged := func() error {
		if err := checkParents(c.Library.Root, rel, false); err != nil {
			return err
		}
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if row.original == nil || !os.SameFile(row.original, info) || info.Size() != row.original.Size() || !info.ModTime().Equal(row.original.ModTime()) || info.Mode().Perm()&0222 == 0 || (readResident != nil && availability(path, nil) != local) {
			return fmt.Errorf("A fájl megváltozott vagy már nem érhető el helyben")
		}
		return nil
	}
	if err := unchanged(); err != nil {
		return err
	}
	applog.Info.Printf("Helyben végzett címkeírás és ellenőrzés: %q", path)
	return metadata.WriteSuggestions(path, row.Suggestions, unchanged)
}
