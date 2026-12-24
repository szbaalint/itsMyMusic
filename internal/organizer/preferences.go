package organizer

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"itsMyMusic/internal/update"
)

type Preferences struct {
	Language     string
	Parallel     bool
	Threads      int
	CheckUpdates bool
	UpdateURL    string
	Home         string
}

func (p Preferences) Workers() int {
	if !p.Parallel {
		return 1
	}
	return max(1, min(p.Threads, 32))
}

func defaultHome() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	home := filepath.Join(dir, "itsMyMusic")
	if _, err := os.Lstat(home); !os.IsNotExist(err) {
		return home, err
	}
	legacy := filepath.Join(dir, "MusicOrganizer")
	if _, err := os.Stat(legacy); os.IsNotExist(err) {
		return home, nil
	} else if err != nil {
		return "", err
	}
	return home, importLegacyHome(dir, legacy, home)
}

// Publish only a complete copy. Keep the old profile and custom Home intact.
func importLegacyHome(dir, legacy, home string) error {
	stage, err := os.MkdirTemp(dir, ".itsMyMusic-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	for _, file := range []string{"home.txt", "settings.json", "playlists.json", "last-folder.txt", "optimized-folders.json"} {
		data, err := os.ReadFile(filepath.Join(legacy, file))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if file == "home.txt" && strings.EqualFold(filepath.Clean(strings.TrimSpace(string(data))), legacy) {
			continue
		}
		if err = os.WriteFile(filepath.Join(stage, file), data, 0600); err != nil {
			return err
		}
	}
	if err = os.Rename(stage, home); err != nil {
		if info, e := os.Stat(home); e == nil && info.IsDir() {
			return nil
		}
	}
	return err
}

// The default location holds a pointer so both executables can find a custom home.
func activeHome() (string, error) {
	dir, err := defaultHome()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(filepath.Join(dir, "home.txt"))
	if os.IsNotExist(err) {
		return dir, nil
	}
	if err != nil {
		return "", err
	}
	path := strings.TrimSpace(string(data))
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("Érvénytelen Home mappa")
	}
	return filepath.Clean(path), nil
}

func LoadPreferences() (Preferences, error) {
	home, err := activeHome()
	p := Preferences{Language: "en", Parallel: true, Threads: 4, Home: home, UpdateURL: update.DefaultURL}
	if err != nil {
		return p, err
	}
	data, err := os.ReadFile(filepath.Join(home, "settings.json"))
	if os.IsNotExist(err) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	err = json.Unmarshal(data, &p)
	if p.Language != "hu" {
		p.Language = "en"
	}
	if p.UpdateURL == "" {
		p.UpdateURL = update.DefaultURL
	}
	p.Home = home
	return p, err
}

func writeConfig(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "config-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if err == nil {
		// The rename must not become durable before the contents.
		err = tmp.Sync()
	}
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), path)
}

func SavePreferences(p Preferences) error {
	if p.Language == "" {
		p.Language = "en"
	}
	if p.Language != "en" && p.Language != "hu" {
		return fmt.Errorf("Nem támogatott nyelv")
	}
	p.UpdateURL = strings.TrimSpace(p.UpdateURL)
	p.Home = strings.TrimSpace(p.Home)
	if !filepath.IsAbs(p.Home) {
		return fmt.Errorf("Válassz teljes elérési utat a Home mappához")
	}
	p.Home = filepath.Clean(p.Home)
	if !p.Parallel && (p.Threads < 1 || p.Threads > 32) {
		p.Threads = 4
	}
	if p.Threads < 1 || p.Threads > 32 {
		return fmt.Errorf("A letöltési szálak száma 1 és 32 közötti egész szám legyen")
	}
	if p.CheckUpdates && !update.ValidURL(p.UpdateURL) {
		return fmt.Errorf("GitHub-kiadási címet adj meg, például %s", update.DefaultURL)
	}
	if p.UpdateURL != "" {
		u, err := url.ParseRequestURI(p.UpdateURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
			return fmt.Errorf("Adj meg érvényes HTTP vagy HTTPS frissítési címet")
		}
	}
	old, err := activeHome()
	if err != nil {
		return err
	}
	base, err := defaultHome()
	if err != nil {
		return err
	}
	if old != p.Home {
		// Do not take ownership of an unrelated directory with conflicting files.
		known := p.Home == base
		if data, err := os.ReadFile(filepath.Join(p.Home, "settings.json")); err == nil {
			var previous Preferences
			if json.Unmarshal(data, &previous) != nil || previous.Home != p.Home {
				return fmt.Errorf("A célmappában már van másik settings.json fájl. Válassz külön mappát")
			}
			known = true
		} else if !os.IsNotExist(err) {
			return err
		}
		if !known {
			for _, name := range []string{"last-folder.txt", "optimized-folders.json", "playlists.json", mainFoldersFile} {
				if _, err := os.Lstat(filepath.Join(p.Home, name)); !os.IsNotExist(err) {
					return fmt.Errorf("A célmappában már van %s fájl. Válassz külön mappát", name)
				}
			}
		}
		for _, name := range []string{"last-folder.txt", "optimized-folders.json", "playlists.json", mainFoldersFile} {
			data, err := os.ReadFile(filepath.Join(old, name))
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return err
			}
			target := filepath.Join(p.Home, name)
			if existing, err := os.ReadFile(target); err == nil {
				if string(existing) == string(data) {
					continue
				}
				// Keep the previous contents when switching back to a used directory.
				if err = writeConfig(target+".bak", existing); err != nil {
					return err
				}
			} else if !os.IsNotExist(err) {
				return err
			}
			if err = writeConfig(target, data); err != nil {
				return err
			}
		}
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	if err = writeConfig(filepath.Join(p.Home, "settings.json"), data); err != nil {
		return err
	}
	if old == p.Home {
		return nil
	}
	return writeConfig(filepath.Join(base, "home.txt"), []byte(p.Home))
}
