package organizer

import (
	"fmt"
	"os"
	"path/filepath"

	"itsMyMusic/internal/metadata"
)

type TagBatch struct {
	ID   int
	Rows []TagReview
}
type TagReview struct {
	original     os.FileInfo
	ID           int
	Tags         metadata.Tags
	Suggestions  map[string]metadata.Suggestion
	Warning      string
	NameFallback bool
}

func (c *Catalog) ReviewTags(ids []int) ([]TagReview, error) {
	selected, err := c.selectedFolders(ids)
	if err != nil {
		return nil, err
	}
	rows := []TagReview{}
	for _, entry := range c.Library.Entries {
		if entry.Dir || !selected[entry.Parent] {
			continue
		}
		row := TagReview{ID: entry.ID}
		path := c.paths[entry.ID]
		switch {
		case entry.Problem != "":
			row.Warning = entry.Problem
		case !entry.Audio || !metadata.Supports(entry.Name):
			row.Warning = "Nem támogatott fájltípus"
		case readResident != nil && availability(path, nil) != local:
			row.Warning = "Kihagyva: nem helyi vagy ismeretlen elérhetőségű fájl"
		default:
			rel, err := filepath.Rel(c.Library.Root, path)
			if err != nil {
				return nil, err
			}
			if err = checkParents(c.Library.Root, rel, false); err != nil {
				row.Warning = err.Error()
				break
			}
			// SameFile resolves the Windows file ID lazily. Capture it before the preview.
			info, err := os.Lstat(path)
			if err != nil || !(&node{info: info}).file() || !os.SameFile(info, info) {
				row.Warning = "Nem elérhető vagy speciális fájl"
				break
			}
			row.original = info
			read := metadata.Read
			if readResident != nil {
				read = readResident
			}
			row.Tags, err = read(path)
			supplementErr := metadata.Supplement(path, &row.Tags)
			folder := c.Library.Entries[entry.Parent]
			parent := ""
			if folder.Parent > 0 {
				parent = c.Library.Entries[folder.Parent].Name
			}
			row.Suggestions = metadata.Suggest(row.Tags, entry.Name, folder.Name, parent)
			switch {
			case info.Mode().Perm()&0222 == 0:
				row.Warning = "Csak olvasható fájl."
			case supplementErr != nil && len(row.Suggestions) > 0:
				row.NameFallback = true
			case supplementErr != nil && err != nil:
				row.Warning = "A címkék nem olvashatók."
			case supplementErr != nil:
				row.Warning = "A címkeíró nem tudja kezelni ezt a fájlt."
			}
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// Edit only accepts files from this preview. Paths and original tags stay server-side.
func (batch *TagBatch) Edit(id int, field, value string) (TagReview, error) {
	for i := range batch.Rows {
		row := &batch.Rows[i]
		if row.ID != id {
			continue
		}
		if row.Warning != "" || row.Suggestions == nil {
			break
		}
		if err := row.Tags.Edit(row.Suggestions, field, value); err != nil {
			return TagReview{}, err
		}
		return *row, nil
	}
	return TagReview{}, fmt.Errorf("A fájl nem szerkeszthető ebben az előnézetben")
}

// Removing the proposal restores the original value without writing the file.
func (batch *TagBatch) ResetColumn(field string) {
	for _, row := range batch.Rows {
		if row.Warning == "" {
			delete(row.Suggestions, field)
		}
	}
}
