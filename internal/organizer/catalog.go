package organizer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"itsMyMusic/internal/metadata"
)

// Desktop rows use snapshot indices. The frontend cannot request arbitrary paths.
type Entry struct {
	created                                            int64
	ID, Parent                                         int
	Name, Ext, Modified, Problem, Folder, Availability string
	Dir, Audio, Optimized                              bool
	Size                                               int64
}
type Library struct {
	Root    string
	Entries []Entry
	Warning string
}
type Details struct {
	ID           int
	Availability string
	Tags         *metadata.Tags
}

const (
	local   = "Letöltve"
	cloud   = "Csak a felhőben"
	unknown = "Ismeretlen"
)

// The Windows build supplies a metadata-only probe and a no-recall reader.
var availability = func(path string, info os.FileInfo) string { return unknown }
var readResident func(string) (metadata.Tags, error)

type Catalog struct {
	Library Library
	paths   []string
}

func ScanCatalog(path string) (*Catalog, error) {
	root, err := load(path)
	if err != nil {
		return nil, err
	}
	c := &Catalog{Library: Library{Root: root.name}}
	var visit func(*node, string, int)
	visit = func(n *node, path string, parent int) {
		id := len(c.paths)
		e := Entry{ID: id, Parent: parent, Name: n.name, Dir: n.directory()}
		if parent >= 0 {
			e.Folder = c.paths[parent]
		} else {
			e.Name = filepath.Base(path)
			if e.Name == string(filepath.Separator) {
				e.Name = path
			}
		}
		if e.Dir {
			e.created = folderStamp(n.info)
		}
		if n.info != nil {
			e.Modified = n.info.ModTime().Local().Format("2006-01-02 15:04:05")
		}
		if n.err != nil {
			e.Problem = n.err.Error()
		} else if e.Dir && len(n.children) == 0 {
			e.Availability = availability(path, n.info)
		} else if !e.Dir && (n.file() || n.info.Mode().Type() == os.ModeIrregular) {
			e.Availability = availability(path, n.info)
			if !n.file() && e.Availability == unknown {
				e.Problem = "Kihagyott speciális fájl"
			}
			e.Size = n.info.Size()
			e.Ext = strings.TrimPrefix(filepath.Ext(n.name), ".")
			e.Audio = e.Problem == "" && (metadata.Supports(n.name) || strings.EqualFold(e.Ext, "wav"))
		} else if !e.Dir {
			e.Problem = "Kihagyott hivatkozás vagy speciális fájl"
		}
		c.paths = append(c.paths, path)
		c.Library.Entries = append(c.Library.Entries, e)
		for _, child := range n.children {
			visit(child, filepath.Join(path, child.name), id)
		}
	}
	visit(root, root.name, -1)
	return c, nil
}

func (c *Catalog) Details(id int, automatic bool) (Details, error) {
	if c == nil || id < 0 || id >= len(c.paths) || !c.Library.Entries[id].Audio {
		return Details{}, fmt.Errorf("Nem támogatott fájl")
	}
	path := c.paths[id]
	d := Details{ID: id}
	read := metadata.Read
	if automatic {
		d.Availability = availability(path, nil)
		if d.Availability != local || readResident == nil {
			return d, nil
		}
		read = readResident
	} else if availability(path, nil) == cloud {
		if _, err := c.Download(id); err != nil {
			return d, err
		}
	}
	m, err := read(path)
	if !automatic {
		d.Availability = availability(path, nil)
	}
	if err == nil {
		d.Tags = &m
	}
	return d, err
}
