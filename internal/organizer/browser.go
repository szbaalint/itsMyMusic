package organizer

import (
	"fmt"
	"path/filepath"
	"strings"

	"itsMyMusic/internal/metadata"
)

type folderView struct {
	folder  *node
	path    string
	dirs    int
	index   int
	files   bool
	music   bool
	message string
}

func newView(folder *node, path string) folderView {
	v := folderView{folder: folder, path: path, files: true}
	// scan places directories before files.
	for v.dirs < len(folder.children) && folder.children[v.dirs].directory() {
		v.dirs++
	}
	for _, n := range folder.children[v.dirs:] {
		if n.music != (metadata.Tags{}) {
			v.music = true
			break
		}
	}
	return v
}

func (v *folderView) entries() []*node {
	if v.files {
		return v.folder.children
	}
	return v.folder.children[:v.dirs]
}

func (v *folderView) screen(width, height int) string {
	items := v.entries()
	count := len(items)
	status := fmt.Sprintf("%d/%d  |  %d mappa, %d fájl", min(v.index+1, count), count, v.dirs, len(v.folder.children)-v.dirs)
	if v.folder.err != nil {
		status = v.folder.details()
	}
	cols := browserColumns(width, v.music)
	if count > 0 && items[v.index].err != nil {
		status = items[v.index].details()
	}
	if v.message != "" {
		status = v.message
	}
	help := "↑↓ PgUp/PgDn  Enter  ← Vissza  F Fájlok  D Meghajtók  Esc"
	help = "M ID3-oszlopok  " + help
	header := []string{status + "  |  " + v.path, "I ID3  Shift+I Mappa  " + help, cols.header()}
	empty := "(Üres mappa)"
	if len(v.folder.children) > 0 {
		empty = "Nincs almappa. F: fájlok megjelenítése"
	}
	return tabBar(width, false) + listScreen(width, height-1, v.index, count, header, empty, func(i int) (string, string) {
		return cols.row(items[i])
	})
}

func browse(root *node, size func() (int, int), draw func(string), key func() string) string {
	stack := []folderView{newView(root, root.name)}
	var matches results
	showingResults := false
	var manual, showMusic bool
	for {
		v := &stack[len(stack)-1]
		width, height := size()
		if manual {
			v.music = showMusic
			matches.music = showMusic
		}
		if showingResults {
			draw(matches.screen(width, height))
		} else {
			draw(v.screen(width, height))
			v.message = ""
		}
		k := key()
		if query, ok := strings.CutPrefix(k, "search:"); ok {
			matches = search(root, query)
			showingResults = true
			continue
		}
		if k == "music" {
			manual = true
			showMusic = !v.music
			if showingResults {
				showMusic = !matches.music
			}
			continue
		}
		if k == "tab" {
			showingResults = !showingResults
			continue
		}
		if showingResults {
			switch k {
			case "exit", "escape", "drives":
				return k
			case "open":
				if len(matches.hits) > 0 {
					stack = matches.hits[matches.index].location(root)
					showingResults = false
				}
			case "back":
				showingResults = false
			default:
				matches.index = move(matches.index, len(matches.hits), pageRows(height), k)
			}
			continue
		}
		switch k {
		case "escape", "exit", "drives":
			return k
		case "loadFolderTags":
			v.loadFolderTags(func() {
				if manual {
					v.music = showMusic
				}
				draw(v.screen(width, height))
			})
		case "loadTags":
			items := v.entries()
			if len(items) == 0 || v.index < v.dirs {
				v.message = "Jelölj ki egy zenefájlt."
				continue
			}
			item := items[v.index]
			if !item.file() || !metadata.Supports(item.name) {
				v.message = "Nem támogatott fájl."
				continue
			}
			v.message = "ID3 betöltése… " + item.name
			draw(v.screen(width, height))
			tags, err := metadata.Read(filepath.Join(v.path, item.name))
			if err != nil {
				v.message = "Nem olvasható a címke: " + err.Error()
				continue
			}
			item.music = tags
			if tags == (metadata.Tags{}) {
				v.message = "Nincs megjeleníthető zenei címke."
			} else {
				v.music = true
				v.message = "Zenei címkék betöltve."
				if tags.Length == "" {
					v.message += " Nincs játékidő a címkékben."
				}
			}
		case "files":
			v.files = !v.files
			v.index = min(v.index, max(0, len(v.entries())-1))
		case "up", "down", "pageUp", "pageDown":
			v.index = move(v.index, len(v.entries()), pageRows(height), k)
		case "back":
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
		case "open":
			if v.index < v.dirs {
				child := v.folder.children[v.index]
				stack = append(stack, newView(child, filepath.Join(v.path, child.name)))
			}
		}
	}
}

func (v *folderView) loadFolderTags(refresh func()) {
	var tracks []*node
	for _, item := range v.folder.children[v.dirs:] {
		if item.file() && metadata.Supports(item.name) {
			tracks = append(tracks, item)
		}
	}
	if len(tracks) == 0 {
		v.message = "Nincs támogatott zenefájl ebben a mappában."
		return
	}
	v.files = true
	v.music = true
	var tagged, lengths, failed int
	type trackResult struct {
		item *node
		tags metadata.Tags
		err  error
	}
	prefs, err := LoadPreferences()
	if err != nil {
		prefs.Parallel = false
	}
	completed := runWorkers(tracks, prefs.Workers(), func(item *node) trackResult {
		tags, err := metadata.Read(filepath.Join(v.path, item.name))
		return trackResult{item, tags, err}
	})
	for i := range tracks {
		v.message = fmt.Sprintf("ID3 %d/%d", i+1, len(tracks))
		refresh()
		result := <-completed
		item, tags := result.item, result.tags
		if result.err != nil {
			failed++
			continue
		}
		item.music = tags
		if tags != (metadata.Tags{}) {
			tagged++
		}
		if tags.Length != "" {
			lengths++
		}
	}
	v.message = fmt.Sprintf("%d fájl | Címkével: %d | Játékidővel: %d | Hiba: %d", len(tracks), tagged, lengths, failed)
}
