package organizer

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var deviceName = regexp.MustCompile(`(?i)^(con|prn|aux|nul|conin\$|conout\$|(?:com|lpt)[1-9¹²³]) *(?:\.|$)`)

// Rename accepts a single component, never a destination path. A warning
// means the rename succeeded but some saved references could not be updated.
func (c *Catalog) Rename(id int, name string) (string, error) {
	if c == nil || id <= 0 || id >= len(c.paths) || c.Library.Entries[id].Problem != "" {
		return "", fmt.Errorf("Ez az elem nem nevezhető át.")
	}
	if name == "" || deviceName.MatchString(name) || ValidateCollectionFolder(name) != nil {
		return "", fmt.Errorf("Érvénytelen név. Adj meg egy nem foglalt nevet, pont és szóköz nélkül a végén.")
	}
	from := c.paths[id]
	if name == filepath.Base(from) {
		return "", nil
	}
	rel, err := filepath.Rel(c.Library.Root, from)
	if err != nil || !filepath.IsLocal(rel) {
		return "", fmt.Errorf("Érvénytelen forrás.")
	}
	if err := checkParents(c.Library.Root, rel, false); err != nil {
		return "", err
	}
	info, err := os.Lstat(from)
	if err != nil {
		return "", err
	}
	if info.Mode()&os.ModeSymlink != 0 || info.IsDir() != c.Library.Entries[id].Dir {
		return "", fmt.Errorf("A kijelölt elem megváltozott. Frissítsd a nézetet.")
	}
	to := filepath.Join(filepath.Dir(from), name)
	conflict := fmt.Errorf("Ebben a mappában már létezik „%s” nevű fájl vagy mappa.", name)
	if dst, err := os.Lstat(to); err == nil {
		if !strings.EqualFold(from, to) || !os.SameFile(info, dst) {
			return "", conflict
		}
	} else if !os.IsNotExist(err) {
		return "", err
	}
	// The destination may appear after Lstat. Never replace it.
	if err := moveNew(from, to); err != nil {
		if os.IsExist(err) {
			return "", conflict
		}
		return "", err
	}
	moved := map[string]string{}
	flags := map[string]bool{}
	prefix := from + string(filepath.Separator)
	for i, path := range c.paths {
		if path != from && !strings.HasPrefix(path, prefix) {
			continue
		}
		target := to + path[len(from):]
		entry := c.Library.Entries[i]
		if !entry.Dir {
			moved[flagKey(path)] = target
		} else if entry.Optimized {
			flags[target] = true
		}
	}
	var warnings []string
	if err := relinkPlaylists(moved); err != nil {
		warnings = append(warnings, "Lejátszási listák: "+err.Error())
	}
	if err := updateFlags(flags); err != nil {
		warnings = append(warnings, "Mappajelölések: "+err.Error())
	}
	return strings.Join(warnings, " · "), nil
}
