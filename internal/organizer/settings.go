package organizer

import (
	"os"
	"path/filepath"
)

func settingsPath() (string, error) {
	dir, err := activeHome()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "last-folder.txt"), nil
}

func LastFolder() string {
	path, err := settingsPath()
	if err != nil {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil || !filepath.IsAbs(string(data)) {
		return ""
	}
	return string(data)
}

func SaveFolder(folder string) error {
	path, err := settingsPath()
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(folder), 0600)
}

func previousChoice(key func() string) string {
	for {
		switch k := key(); k {
		case "open", "escape", "exit":
			return k
		}
	}
}
