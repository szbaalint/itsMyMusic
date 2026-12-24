package organizer

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Windows also checks creation time so a replacement at a saved path starts unmarked.
var folderStamp = func(os.FileInfo) int64 { return 0 }

type folderFlags map[string]int64

func flagKey(path string) string { return strings.ToLower(filepath.Clean(path)) }

func readFlags() (folderFlags, string, error) {
	settings, err := settingsPath()
	if err != nil {
		return nil, "", err
	}
	path := filepath.Join(filepath.Dir(settings), "optimized-folders.json")
	flags := folderFlags{}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return flags, path, nil
	}
	if err != nil {
		return nil, path, err
	}
	if err = json.Unmarshal(data, &flags); err != nil {
		return nil, path, err
	}
	if flags == nil {
		return nil, path, fmt.Errorf("Érvénytelen mappajelölések")
	}
	return flags, path, nil
}

func updateFlags(paths map[string]bool) error {
	if len(paths) == 0 {
		return nil
	}
	flags, file, err := readFlags()
	if err != nil {
		return err
	}
	for path, enabled := range paths {
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("Érvénytelen mappa: %s", path)
		}
		key := flagKey(path)
		if enabled {
			flags[key] = folderStamp(info)
		} else {
			delete(flags, key)
		}
	}
	data, err := json.Marshal(flags)
	if err != nil {
		return err
	}
	return writeConfig(file, data)
}

func (c *Catalog) LoadFlags() error {
	flags, _, err := readFlags()
	if err != nil {
		return err
	}
	for i := range c.Library.Entries {
		e := &c.Library.Entries[i]
		if e.Dir {
			stamp, ok := flags[flagKey(c.paths[i])]
			e.Optimized = ok && stamp == e.created
		}
	}
	return nil
}

func (c *Catalog) SetOptimized(id int, enabled bool) error {
	path, err := c.FolderPath(id)
	if err != nil {
		return err
	}
	if err = updateFlags(map[string]bool{path: enabled}); err != nil {
		return err
	}
	c.Library.Entries[id].Optimized = enabled
	return nil
}

func (p *Plan) ApplyAndMark() MoveResult {
	journal, err := journalPath(p.root)
	if err == nil {
		// Never replace the record of an earlier, unfinished batch.
		_, err = recoverJournal(journal)
	}
	if err == nil {
		err = p.writeJournal(journal)
	}
	if err != nil {
		return MoveResult{Error: "Az áthelyezési napló nem menthető: " + err.Error()}
	}
	destinations := map[string]bool{}
	moved := map[string]string{}
	result := p.apply(destinations, moved)
	if result.Moved > 0 && result.Error == "" && p.Collection && p.MainFolder != "" {
		if err := rememberMainFolder(p.MainFolder); err != nil {
			result.Warning = strings.TrimSpace(result.Warning + " A főmappa nevének mentése sikertelen: " + err.Error())
		}
	}
	if err := relinkPlaylists(moved); err != nil {
		result.Warning = strings.TrimSpace(result.Warning + " A lejátszási listák frissítése sikertelen: " + err.Error())
	} else if err := os.Remove(journal); err != nil {
		result.Warning = strings.TrimSpace(result.Warning + " " + err.Error())
	}
	if err := updateFlags(destinations); err != nil {
		result.Warning = strings.TrimSpace(result.Warning + " A mappajelölés mentése sikertelen: " + err.Error())
	}
	return result
}
