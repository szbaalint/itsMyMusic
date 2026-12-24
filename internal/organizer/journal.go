package organizer

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The journal lists every planned move of one collection. It is written before
// the first move and removed once the playlists refer to the new paths.
type moveJournal struct {
	Root  string
	Moves []journalMove
}
type journalMove struct{ Source, Target string }

const journalPrefix = "pending-moves-"

// Keep journals in the default folder, which does not change with the Home setting.
// Separate files let other collections work while a drive is disconnected.
func journalPath(root string) (string, error) {
	dir, err := defaultHome()
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(flagKey(root)))
	return filepath.Join(dir, fmt.Sprintf("%s%x.json", journalPrefix, sum[:8])), nil
}

func (p *Plan) writeJournal(path string) error {
	journal := moveJournal{Root: p.root}
	for _, item := range p.Items {
		if item.Reason != "" {
			continue
		}
		journal.Moves = append(journal.Moves, journalMove{item.Source, item.Target})
		for _, extra := range item.extras {
			journal.Moves = append(journal.Moves, journalMove{extra.Source, item.Target})
		}
	}
	data, err := json.Marshal(journal)
	if err != nil {
		return err
	}
	return writeConfig(path, data)
}

func markDestinations(destinations map[string]bool, root, target string) {
	album := filepath.Dir(target)
	destinations[filepath.Join(root, album)] = true
	top, _, _ := strings.Cut(album, string(filepath.Separator))
	if top != "." && top != "" {
		destinations[filepath.Join(root, top)] = true
	}
}

// A move is complete when only its target exists. Files are never moved here,
// so an interrupted plan can simply be repeated from a new preview.
func recoverJournal(path string) (int, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	var journal moveJournal
	if err = json.Unmarshal(data, &journal); err != nil {
		return 0, err
	}
	if _, err = os.Stat(journal.Root); err != nil {
		// Try again when the drive is available.
		return 0, nil
	}
	moved := map[string]string{}
	destinations := map[string]bool{}
	for _, move := range journal.Moves {
		if !filepath.IsLocal(move.Source) || !filepath.IsLocal(move.Target) {
			return 0, fmt.Errorf("Érvénytelen forrásútvonal")
		}
		source, target := filepath.Join(journal.Root, move.Source), filepath.Join(journal.Root, move.Target)
		if _, err = os.Lstat(source); !os.IsNotExist(err) {
			continue
		}
		if info, err := os.Lstat(target); err != nil || info.IsDir() {
			continue
		}
		moved[flagKey(source)] = target
		markDestinations(destinations, journal.Root, move.Target)
	}
	if err = relinkPlaylists(moved); err != nil {
		return 0, err
	}
	return len(moved), errors.Join(updateFlags(destinations), os.Remove(path))
}

// RecoverMoves finishes the bookkeeping of moves interrupted by a crash.
func RecoverMoves() (int, error) {
	dir, err := defaultHome()
	if err != nil {
		return 0, err
	}
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	total := 0
	var failures []error
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), journalPrefix) || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		n, err := recoverJournal(filepath.Join(dir, entry.Name()))
		total += n
		if err != nil {
			failures = append(failures, err)
		}
	}
	return total, errors.Join(failures...)
}
