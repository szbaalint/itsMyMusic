package organizer

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
)

// Reject links in both the current and proposed folder hierarchy.
func checkParents(root, relative string, create bool) error {
	return checkDir(root, filepath.Dir(relative), create)
}

func checkDir(root, relative string, create bool) error {
	base, err := os.Lstat(root)
	if err != nil {
		return err
	}
	if !base.IsDir() || base.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("A gyökérmappa nem valódi könyvtár: %s", root)
	}
	path := root
	for _, part := range strings.Split(relative, string(filepath.Separator)) {
		path = filepath.Join(path, part)
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			if !create {
				return nil
			}
			if err = os.Mkdir(path, 0755); err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("Nem valódi mappa: %s", path)
		}
	}
	return nil
}

func (item Proposal) validateSource(root string) error {
	if err := checkParents(root, item.Source, false); err != nil {
		return err
	}
	source := filepath.Join(root, item.Source)
	info, err := os.Lstat(source)
	if err != nil {
		return err
	}
	if !(&node{info: info}).file() || !os.SameFile(info, item.original) || info.Size() != item.original.Size() || !info.ModTime().Equal(item.original.ModTime()) || (readResident != nil && availability(source, nil) != local) {
		return fmt.Errorf("Megváltozott a forrásfájl: %s", item.Source)
	}
	return nil
}

func (item Proposal) validate(root string) error {
	if err := item.validateSource(root); err != nil {
		return err
	}
	if err := checkParents(root, item.Target, false); err != nil {
		return err
	}
	if _, err := os.Lstat(filepath.Join(root, item.Target)); err == nil {
		return fmt.Errorf("A cél már létezik")
	} else if !os.IsNotExist(err) {
		return err
	}
	return nil
}

type MoveResult struct {
	Moved                  int
	Error, Warning, Folder string
}

func (p *Plan) Apply() MoveResult { return p.apply(nil, nil) }

func (p *Plan) apply(destinations map[string]bool, moved map[string]string) (result MoveResult) {
	if len(p.Conflicts) > 0 {
		result.Error = "Előbb dönts az ütköző fájlokról."
		return
	}
	// Check the whole batch before making the first directory.
	for _, item := range p.Items {
		if item.Reason != "" {
			continue
		}
		if item.digest != "" {
			for _, file := range append([]Proposal{item}, item.extras...) {
				if err := file.verify(p.root); err != nil {
					result.Error = err.Error()
					return
				}
			}
		}
		if err := item.validate(p.root); err != nil {
			result.Error = item.Source + ": " + err.Error()
			return
		}
	}
	sources := map[string]bool{}
	defer func() { result.Warning = removeEmptySources(p.root, sources) }()
	firstNew := false
	for _, item := range p.Items {
		if item.Reason != "" {
			continue
		}
		album := filepath.Dir(item.Target)
		_, statErr := os.Lstat(filepath.Join(p.root, album))
		err := checkParents(p.root, item.Target, true)
		if err == nil {
			err = item.validate(p.root)
		}
		if err == nil {
			err = moveNew(filepath.Join(p.root, item.Source), filepath.Join(p.root, item.Target))
		}
		if err != nil {
			result.Error = item.Source + ": " + err.Error()
			return
		}
		result.Moved++
		if moved != nil {
			moved[flagKey(filepath.Join(p.root, item.Source))] = filepath.Join(p.root, item.Target)
		}
		if destinations != nil {
			destinations[filepath.Join(p.root, album)] = true
			top, _, _ := strings.Cut(album, string(filepath.Separator))
			if top != "." && top != "" {
				destinations[filepath.Join(p.root, top)] = true
			}
		}
		if result.Folder == "" || (!firstNew && os.IsNotExist(statErr)) {
			result.Folder = album
			firstNew = os.IsNotExist(statErr)
		}
		if folder := filepath.Dir(item.Source); folder != "." && folder != album {
			sources[folder] = true
		}
	}
	// Only discard redundant sources after every move succeeded.
	for _, item := range p.Items {
		if len(item.extras) == 0 {
			continue
		}
		kept := item
		kept.Source = item.Target
		for _, extra := range item.extras {
			if err := kept.verify(p.root); err != nil {
				result.Error = err.Error()
				return
			}
			if err := extra.verify(p.root); err != nil {
				result.Error = err.Error()
				return
			}
			path := filepath.Join(p.root, extra.Source)
			if err := os.Remove(path); err != nil {
				result.Error = err.Error()
				return
			}
			if moved != nil {
				moved[flagKey(path)] = filepath.Join(p.root, item.Target)
			}
			sources[filepath.Dir(extra.Source)] = true
		}
	}

	return
}

// Only consider the immediate parents of files actually moved. Rmdir also
// refuses a directory that gained a file after our emptiness check.
func removeEmptySources(root string, sources map[string]bool) string {
	dirs := make([]string, 0, len(sources))
	for dir := range sources {
		dirs = append(dirs, dir)
	}
	sort.Slice(dirs, func(i, j int) bool { return len(dirs[i]) > len(dirs[j]) })
	var warnings []string
	for _, dir := range dirs {
		if dir == "." || !filepath.IsLocal(dir) {
			continue
		}
		if err := checkDir(root, dir, false); err != nil {
			warnings = append(warnings, err.Error())
			continue
		}
		path := filepath.Join(root, dir)
		entries, err := os.ReadDir(path)
		if err == nil && len(entries) == 0 {
			err = syscall.Rmdir(path)
		}
		if err != nil && !os.IsNotExist(err) {
			warnings = append(warnings, fmt.Sprintf("A mappa megmaradt (%s): %v", dir, err))
		}
	}
	return strings.Join(warnings, " · ")
}
