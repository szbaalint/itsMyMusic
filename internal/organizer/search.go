package organizer

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"itsMyMusic/internal/metadata"
)

type hit struct {
	file    *node
	folder  string
	indices []int
}

type results struct {
	query string
	hits  []hit
	index int
	music bool
}

func search(root *node, query string) results {
	r := results{query: query}
	terms := strings.Fields(strings.ToLower(query))
	if len(terms) == 0 {
		return r
	}
	matches := func(item *node) bool {
		text := item.name
		if t := item.music; item.file() && t != (metadata.Tags{}) {
			text = strings.Join([]string{text, t.Artist, t.Title, t.Album, t.AlbumArtist, t.CatalogNumber, t.Year, t.Length, t.InitialKey, t.BPM}, " ")
			if t.TrackNumber > 0 {
				text += " " + strconv.Itoa(t.TrackNumber)
			}
		}
		text = strings.ToLower(text)
		for _, term := range terms {
			if !strings.Contains(text, term) {
				return false
			}
		}
		return true
	}
	var walk func(*node, string, []int)
	walk = func(folder *node, path string, parents []int) {
		for i, item := range folder.children {
			if (item.directory() || item.file()) && matches(item) {
				indices := append(append([]int(nil), parents...), i)
				if item.music != (metadata.Tags{}) {
					r.music = true
				}
				r.hits = append(r.hits, hit{item, path, indices})
			}
			if item.directory() {
				walk(item, filepath.Join(path, item.name), append(parents, i))
			}
		}
	}
	walk(root, ".", nil)
	return r
}

func (h hit) location(root *node) []folderView {
	var stack []folderView
	path := root.name
	folder := root
	for _, i := range h.indices {
		v := newView(folder, path)
		v.index = i
		stack = append(stack, v)
		folder = folder.children[i]
		path = filepath.Join(path, folder.name)
	}
	if folder.directory() {
		stack = append(stack, newView(folder, path))
	}
	return stack
}

func (r results) screen(width, height int) string {
	count := len(r.hits)
	status := "S  Fájlok, mappák és címkék keresése"
	empty := "Még nincs keresés."
	if r.query != "" {
		status = fmt.Sprintf("%d/%d  |  %s", min(r.index+1, count), count, r.query)
		empty = "Nincs találat."
	}
	if count > 0 {
		status += "  |  " + filepath.Join(r.hits[r.index].folder, r.hits[r.index].file.name)
	}
	// Reserve space for the relative path while keeping the same view modes
	// and wide-screen threshold as the folder browser.
	pathWidth := min(48, max(8, width/5))
	if width >= 130 {
		pathWidth = min(pathWidth, width-114)
	}
	tableWidth := width - pathWidth - 1
	cols := fitColumns(tableWidth, r.music, width >= 130)
	help := "Enter Megnyitás  ↑↓ PgUp/PgDn  Esc Kilépés"
	help = "M ID3-oszlopok  " + help
	header := []string{status, help, fmt.Sprintf("%-*s Mappa", tableWidth-1, cols.header())}
	return tabBar(width, true) + listScreen(width, height-1, r.index, count, header, empty, func(i int) (string, string) {
		h := r.hits[i]
		line, color := cols.row(h.file)
		return fmt.Sprintf("%-*s %s", tableWidth-3, line, h.folder), color
	})
}

func searchPrompt(width int, draw func(string), key func() string) string {
	var text []rune
	for {
		start := max(0, len(text)-max(1, width-5))
		draw("Fájlok, mappák és címkék keresése  |  Enter Keresés  Esc Mégse\n> " + string(text[start:]) + "▏")
		switch k := key(); k {
		case "escape":
			return "cancel"
		case "exit":
			return "exit"
		case "open":
			if len(text) > 0 {
				return "search:" + string(text)
			}
		case "back":
			if len(text) > 0 {
				text = text[:len(text)-1]
			}
		default:
			text = append(text, []rune(k)...)
		}
	}
}
