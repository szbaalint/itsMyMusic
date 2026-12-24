package organizer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

const mainFoldersFile = "main-folders.json"

func mainFolderHistory() ([]string, error) {
	home, err := activeHome()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(home, mainFoldersFile))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var names []string
	if err = json.Unmarshal(data, &names); err != nil {
		return nil, err
	}
	return names, nil
}

// Preserve the first spelling, but put the most recent destination first.
func rememberMainFolder(name string) error {
	names, err := mainFolderHistory()
	if err != nil {
		return err
	}
	next := []string{name}
	for _, old := range names {
		if strings.EqualFold(old, name) {
			next[0] = old
		} else {
			next = append(next, old)
		}
	}
	data, err := json.Marshal(next)
	if err != nil {
		return err
	}
	home, err := activeHome()
	if err != nil {
		return err
	}
	return writeConfig(filepath.Join(home, mainFoldersFile), data)
}
