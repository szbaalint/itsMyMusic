package organizer

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"itsMyMusic/internal/metadata"
)

type FileInfo struct {
	Path, Modified, Availability string
	Size                         int64
	Report                       *metadata.Report
}

// Inspect is only called on explicit user action. A partial read of the tags
// alone may leave the audio stream online-only.
func (c *Catalog) Inspect(id int) (FileInfo, error) {
	var result FileInfo
	if c == nil || id < 0 || id >= len(c.paths) {
		return result, fmt.Errorf("Érvénytelen fájlazonosító")
	}
	entry := c.Library.Entries[id]
	if entry.Dir || entry.Problem != "" {
		return result, fmt.Errorf("A bejegyzés nem olvasható fájl")
	}
	path := c.paths[id]
	state := availability(path, nil)
	f, err := os.Open(path)
	if err != nil {
		return result, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return result, err
	}
	if state == cloud || entry.Availability == cloud {
		if err := readEntireFile(context.Background(), f, info.Size()); err != nil {
			return result, err
		}
		if _, err = f.Seek(0, io.SeekStart); err != nil {
			return result, err
		}
	}
	result = FileInfo{Path: path, Size: info.Size(), Modified: info.ModTime().Format("2006-01-02 15:04:05")}
	if entry.Audio {
		report := metadata.Inspect(f, path)
		result.Report = &report
	}
	result.Availability = availability(path, nil)
	return result, nil
}

type contextReader struct {
	ctx context.Context
	io.Reader
}

func (r contextReader) Read(b []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.Reader.Read(b)
}

func readEntireFile(ctx context.Context, f *os.File, size int64) error {
	n, err := io.Copy(io.Discard, contextReader{ctx, f})
	if err != nil {
		return fmt.Errorf("Sikertelen letöltés: %w", err)
	}
	if n != size {
		return fmt.Errorf("Hiányos letöltés (%d / %d bájt)", n, size)
	}
	return nil
}

// Probe at analysis time, since sync state can change after the initial scan.
func (c *Catalog) CloudFiles(ids []int) ([]int, error) {
	selected, err := c.selectedFolders(ids)
	if err != nil {
		return nil, err
	}
	files := []int{}
	for _, e := range c.Library.Entries {
		if selected[e.Parent] && !e.Dir && e.Problem == "" && availability(c.paths[e.ID], nil) == cloud {
			files = append(files, e.ID)
		}
	}
	return files, nil
}

func (c *Catalog) Download(ctx context.Context, id int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if c == nil || id < 0 || id >= len(c.paths) {
		return "", fmt.Errorf("Érvénytelen fájlazonosító")
	}
	entry := c.Library.Entries[id]
	if entry.Dir || entry.Problem != "" {
		return "", fmt.Errorf("Nem olvasható fájl")
	}
	path := c.paths[id]
	rel, err := filepath.Rel(c.Library.Root, path)
	if err != nil {
		return "", err
	}
	if err = checkParents(c.Library.Root, rel, false); err != nil {
		return "", err
	}
	if state := availability(path, nil); state != cloud {
		return state, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	if err = readEntireFile(ctx, f, info.Size()); err != nil {
		return "", err
	}
	return availability(path, nil), nil
}
