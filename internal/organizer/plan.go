package organizer

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf16"

	"itsMyMusic/internal/metadata"
)

// Only the catalog creates paths. The UI receives a preview and approves its ID.
type Proposal struct {
	Source, Target, Reason string
	Companion              bool
	FileID                 int
	digest                 string
	extras                 []Proposal
	original               os.FileInfo
	tags                   *metadata.Tags
}
type Plan struct {
	GroupByArtist bool
	GroupByAlbum  bool
	Collection    bool
	MainFolder    string
	MainFolders   []string
	Choices       []AlbumChoice
	ID            int
	Items         []Proposal
	Conflicts     []Conflict
	Removed       []string
	originals     []Proposal
	decisions     map[string]ConflictDecision
	Count         int
	root          string
}

var windowsChars = strings.NewReplacer("/", "／", "\\", "＼", ":", "：", "*", "＊", "?", "？", "\"", "＂", "<", "＜", ">", "＞", "|", "｜")

func targetName(t metadata.Tags, ext string) (string, string) {
	return groupedTarget(t, ext, true, true)
}

func groupedTarget(t metadata.Tags, ext string, groupByArtist, groupByAlbum bool) (string, string) {
	var missing []string
	if t.Artist == "" {
		missing = append(missing, "előadó")
	}
	if t.Title == "" {
		missing = append(missing, "cím")
	}
	if len(missing) > 0 {
		return "", "Hiányzó vagy hibás címke: " + strings.Join(missing, ", ")
	}
	parts := []string{t.Artist}
	if album := strings.TrimSpace(t.Album); groupByAlbum && album != "" {
		if t.AlbumArtist != "" {
			parts[0] = t.AlbumArtist
		}
		code := strings.TrimSpace(t.CatalogNumber)
		for strings.HasPrefix(code, "[") && strings.HasSuffix(code, "]") {
			code = strings.TrimSpace(code[1 : len(code)-1])
		}
		if code != "" {
			album = "[" + code + "] " + album
		}
		if len(t.Year) == 4 && t.Year[0] != '0' && strings.Trim(t.Year, "0123456789") == "" {
			album += " (" + t.Year + ")"
		}
		parts = append(parts, album)
	} else if groupByAlbum {
		parts = append(parts, "Unknown Album")
	}
	name := t.Artist + " - " + metadata.CleanTitle(t.Artist, t.Title) + ext
	if t.TrackNumber > 0 {
		name = fmt.Sprintf("%02d. %s", t.TrackNumber, name)
	}
	if !groupByArtist {
		parts = parts[1:]
	}
	parts = append(parts, t.FilenamePrefix()+name)
	for i, part := range parts {
		name := windowsChars.Replace(part)
		if i < len(parts)-1 {
			// Windows folders cannot end in a dot or space. The tag keeps it.
			name = strings.TrimRight(name, " .")
		}
		if name == "" || strings.TrimRight(name, " .") != name || len(utf16.Encode([]rune(name))) > 255 || !filepath.IsLocal(name) {
			return "", "Érvénytelen vagy túl hosszú Windows-fájlnév"
		}
		parts[i] = name
	}
	return filepath.Join(parts...), ""
}

type AlbumChoice struct {
	Folder   string
	Albums   []string
	Selected string
}

func (c *Catalog) selectedFolders(ids []int) (map[int]bool, error) {
	if c == nil || len(ids) == 0 {
		return nil, fmt.Errorf("Nincs kijelölt mappa")
	}
	selected := map[int]bool{}
	for _, id := range ids {
		if id < 0 || id >= len(c.paths) || !c.Library.Entries[id].Dir {
			return nil, fmt.Errorf("Érvénytelen mappakijelölés")
		}
		selected[id] = true
	}
	return selected, nil
}

func (c *Catalog) PlanFolders(ids []int) (*Plan, error) {
	return c.PlanLayout(ids, false, "", true, true)
}

func ValidateCollectionFolder(name string) error {
	if name != "" && (windowsChars.Replace(name) != name || !filepath.IsLocal(name) || strings.HasSuffix(name, ".") || strings.TrimSpace(name) != name || strings.IndexFunc(name, func(r rune) bool { return r < 32 }) >= 0 || len(utf16.Encode([]rune(name))) > 255) {
		return fmt.Errorf("Egyetlen érvényes Windows-mappanevet adj meg útvonal nélkül.")
	}
	return nil
}

func (c *Catalog) PlanCollection(ids []int, folder string) (*Plan, error) {
	if err := ValidateCollectionFolder(folder); err != nil {
		return nil, err
	}
	return c.PlanLayout(ids, true, folder, true, false)
}

func (c *Catalog) PlanLayout(ids []int, collection bool, mainFolder string, groupByArtist, groupByAlbum bool) (*Plan, error) {
	selected, err := c.selectedFolders(ids)
	if err != nil {
		return nil, err
	}
	p := &Plan{root: c.Library.Root, Items: []Proposal{}}
	p.MainFolders, _ = mainFolderHistory()

	for _, e := range c.Library.Entries {
		if e.Dir || !selected[e.Parent] {
			continue
		}
		path := c.paths[e.ID]
		rel, err := filepath.Rel(p.root, path)
		if err != nil || !filepath.IsLocal(rel) {
			return nil, fmt.Errorf("Érvénytelen forrásútvonal")
		}
		item := Proposal{Source: rel, FileID: e.ID}
		switch {
		case e.Problem != "":
			item.Reason = e.Problem
		default:
			item.Companion = !e.Audio || !metadata.Supports(e.Name)
			item.analyze(p.root, path)
		}
		p.Items = append(p.Items, item)
	}
	return p, p.Retarget(collection, mainFolder, groupByArtist, groupByAlbum)
}

// Reuse the original file identities and tags, but recheck every destination.
func (p *Plan) Retarget(collection bool, mainFolder string, groupByArtist, groupByAlbum bool) error {
	if !collection {
		mainFolder = ""
	}
	if err := ValidateCollectionFolder(mainFolder); err != nil {
		return err
	}
	p.Collection, p.MainFolder, p.GroupByArtist = collection, mainFolder, groupByArtist
	p.GroupByAlbum = groupByAlbum
	if p.originals != nil {
		p.Items = p.originals
	}
	p.Choices = nil
	albums := map[string]map[string]bool{}
	for i := range p.Items {
		item := &p.Items[i]
		if item.Companion && item.original != nil {
			item.Reason, item.Target = "", ""
		}
		if item.tags == nil {
			continue
		}
		item.setTarget(p)
		if item.Target != "" && (item.Reason == "" || strings.EqualFold(item.Source, item.Target)) {
			folder := filepath.Dir(item.Source)
			if albums[folder] == nil {
				albums[folder] = map[string]bool{}
			}
			albums[folder][filepath.Dir(item.Target)] = true
		}
	}
	seen := map[string]bool{}
	for _, item := range p.Items {
		folder := filepath.Dir(item.Source)
		if !item.Companion || item.Reason != "" || seen[folder] {
			continue
		}
		seen[folder] = true
		choice := AlbumChoice{Folder: folder}
		for album := range albums[folder] {
			choice.Albums = append(choice.Albums, album)
		}
		sort.Strings(choice.Albums)
		if len(choice.Albums) == 1 {
			choice.Selected = choice.Albums[0]
		}
		p.Choices = append(p.Choices, choice)
	}
	p.originals = p.Items
	p.resolve()
	return nil
}

// Select only destinations inferred from tracks in the same source folder.
func (p *Plan) ChooseAlbum(index, album int) error {
	if index < 0 || index >= len(p.Choices) || album < -1 || album >= len(p.Choices[index].Albums) {
		return fmt.Errorf("Érvénytelen célmappa")
	}
	choice := &p.Choices[index]
	choice.Selected = ""
	if album >= 0 {
		choice.Selected = choice.Albums[album]
	}
	p.resolve()
	return nil
}

func (p *Plan) resolve() {
	p.Items = []Proposal{}
	p.Conflicts = nil
	p.Removed = nil
	p.Count = 0
	choices := map[string]AlbumChoice{}
	for _, c := range p.Choices {
		choices[c.Folder] = c
	}
	groups := map[string][]Proposal{}
	var keys []string
	for _, item := range p.originals {
		if item.Companion && item.original != nil {
			choice := choices[filepath.Dir(item.Source)]
			item.Target = ""
			item.Reason = "Nincs azonosítható célmappa ebben a mappában"
			if len(choice.Albums) > 1 {
				item.Reason = "Nincs kiválasztott célmappa"
			}
			if choice.Selected != "" {
				item.Target = filepath.Join(choice.Selected, filepath.Base(item.Source))
				item.Reason = ""
				item.checkTarget(p.root)
			}
		}
		if item.Reason != "" {
			p.Items = append(p.Items, item)
			continue
		}
		key := strings.ToUpper(item.Target)
		if len(groups[key]) == 0 {
			keys = append(keys, key)
		}
		groups[key] = append(groups[key], item)
	}
	for _, key := range keys {
		group := groups[key]
		if len(group) == 1 {
			p.add(group[0])
			continue
		}
		p.compare(group)
	}
	p.restoreDecisions()
}

func (item *Proposal) analyze(root, path string) {
	if err := checkParents(root, item.Source, false); err != nil {
		item.Reason = err.Error()
		return
	}
	info, err := os.Lstat(path)
	if err != nil || !(&node{info: info}).file() {
		item.Reason = "Nem elérhető vagy speciális fájl"
		return
	}
	read := metadata.Read
	if readResident != nil {
		if state := availability(path, nil); state != local {
			item.Reason = "Kihagyva, elérhetőség: " + state
			return
		}
		read = readResident
	}
	item.original = info
	if item.Companion {
		return
	}
	// Read the file again after the tag step. Some containers expose fields
	// such as the catalog number only through the writer's reader.
	tags, err := read(path)
	if supplementErr := metadata.Supplement(path, &tags); supplementErr != nil && err != nil {
		item.Reason = "Címkeolvasási hiba: " + err.Error()
		return
	}
	item.tags = &tags
}

func (item *Proposal) setTarget(p *Plan) {
	item.Target, item.Reason = groupedTarget(*item.tags, filepath.Ext(item.Source), p.GroupByArtist, p.GroupByAlbum)
	if item.Reason != "" {
		return
	}
	if p.MainFolder != "" {
		item.Target = filepath.Join(p.MainFolder, item.Target)
	}
	item.checkTarget(p.root)
}

func (item *Proposal) checkTarget(root string) {
	if strings.EqualFold(item.Source, item.Target) {
		item.Reason = "Már a helyén van"
		return
	}
	if err := item.validate(root); err != nil {
		item.Reason = err.Error()
	}
}
