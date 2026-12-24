package organizer

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"itsMyMusic/internal/metadata"
)

type node struct {
	music    metadata.Tags
	name     string
	info     os.FileInfo
	children []*node
	err      error
}

var cloudPlaceholder func(os.FileInfo) bool

func (n *node) file() bool {
	if n.info == nil {
		return false
	}
	mode := n.info.Mode()
	return mode.IsRegular() || (mode.Type() == os.ModeIrregular && cloudPlaceholder != nil && cloudPlaceholder(n.info))
}

func (n *node) directory() bool {
	return n.info != nil && n.info.IsDir() && n.info.Mode()&os.ModeSymlink == 0
}

func (n *node) scan(path string) {
	entries, err := os.ReadDir(path)
	n.err = err
	for _, entry := range entries {
		info, e := entry.Info()
		child := &node{name: entry.Name(), info: info, err: e}
		if child.directory() {
			child.scan(filepath.Join(path, child.name))
		}
		n.children = append(n.children, child)
	}
	sort.SliceStable(n.children, func(i, j int) bool {
		a, b := n.children[i], n.children[j]
		if a.directory() != b.directory() {
			return a.directory()
		}
		return strings.ToLower(a.name) < strings.ToLower(b.name)
	})
}

func load(path string) (*node, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("Nem mappa: %s", path)
	}
	root := &node{name: path, info: info}
	root.scan(path)
	return root, root.err
}
