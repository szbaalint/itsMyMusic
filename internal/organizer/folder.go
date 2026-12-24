package organizer

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

func (c *Catalog) FolderPath(id int) (string, error) {
	if c == nil || id < 0 || id >= len(c.paths) || !c.Library.Entries[id].Dir {
		return "", fmt.Errorf("Érvénytelen mappakijelölés")
	}
	return c.paths[id], nil
}

type folderRemoval struct {
	path, relative string
	original       os.FileInfo
	empty          bool
}

func (c *Catalog) inspectRemoval(id int) (folderRemoval, error) {
	var item folderRemoval
	path, err := c.FolderPath(id)
	if err != nil {
		return item, err
	}
	rel, err := filepath.Rel(c.Library.Root, path)
	if err != nil || rel == "." || !filepath.IsLocal(rel) {
		return item, fmt.Errorf("A gyűjtemény gyökérmappája nem törölhető")
	}
	if err = checkDir(c.Library.Root, rel, false); err != nil {
		return item, err
	}
	f, err := os.Open(path)
	if err != nil {
		return item, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return item, err
	}
	entries, err := f.ReadDir(1)
	if err != nil && err != io.EOF {
		return item, err
	}
	return folderRemoval{path, rel, info, len(entries) == 0}, nil
}

func (item folderRemoval) validate(root string) error {
	if err := checkDir(root, item.relative, false); err != nil {
		return err
	}
	current, err := os.Lstat(item.path)
	if err != nil {
		return err
	}
	if !os.SameFile(item.original, current) || !current.ModTime().Equal(item.original.ModTime()) {
		return fmt.Errorf("A mappa időközben megváltozott: %s", item.path)
	}
	return nil
}

// Validate every sibling before asking once. Cancellation applies to the whole batch.
func (c *Catalog) DeleteFolders(ids []int, confirm func([]string, int) (bool, error)) (int, error) {
	selected, err := c.selectedFolders(ids)
	if err != nil {
		return 0, err
	}
	items := make([]folderRemoval, 0, len(selected))
	paths := make([]string, 0, len(selected))
	nonempty := 0
	for _, id := range ids {
		if !selected[id] {
			continue
		}
		delete(selected, id)
		if c.Library.Entries[id].Parent != c.Library.Entries[ids[0]].Parent {
			return 0, fmt.Errorf("Csak egy mappán belül lehet több elemet törölni")
		}
		item, err := c.inspectRemoval(id)
		if err != nil {
			return 0, err
		}
		if !item.empty {
			nonempty++
		}
		items = append(items, item)
		paths = append(paths, item.path)
	}
	if nonempty > 0 {
		approved, err := confirm(paths, nonempty)
		if err != nil || !approved {
			return 0, err
		}
	}
	for _, item := range items {
		if err := item.validate(c.Library.Root); err != nil {
			return 0, err
		}
	}
	for i, item := range items {
		if err := item.validate(c.Library.Root); err != nil {
			return i, err
		}
		if item.empty {
			// Rmdir cannot remove content added after the initial check.
			err = syscall.Rmdir(item.path)
		} else {
			err = os.RemoveAll(item.path)
		}
		if err != nil {
			return i, err
		}
	}
	return len(items), nil
}
