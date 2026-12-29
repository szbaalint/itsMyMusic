package organizer

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

type BackupStatus struct {
	Path      string
	Completed int64
	Warning   string
}

type BackupSize struct {
	Files                       int
	Bytes, Estimate, CloudBytes int64
	CloudFiles                  int
}

type backupEntry struct {
	path, name string
	info       os.FileInfo
	cloud      bool
}

func backupHistory() (string, map[string]BackupStatus, error) {
	home, err := activeHome()
	if err != nil {
		return "", nil, err
	}
	path := filepath.Join(home, "backups.json")
	history := map[string]BackupStatus{}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return path, history, nil
	}
	if err == nil {
		err = json.Unmarshal(data, &history)
	}
	if err == nil && history == nil {
		err = errors.New("Érvénytelen mentési előzmények")
	}
	return path, history, err
}

func (c *Catalog) LastBackup() (BackupStatus, error) {
	_, history, err := backupHistory()
	return history[flagKey(c.Library.Root)], err
}

// Hydrated Windows cloud placeholders can retain ModeIrregular even when
// the provider reports that all data is now resident.
func backupFileMode(mode os.FileMode, state string) bool {
	return mode.IsRegular() || (mode.Type() == os.ModeIrregular && (state == cloud || state == local))
}

func (c *Catalog) backupEntries(ctx context.Context) ([]backupEntry, BackupSize, error) {
	var entries []backupEntry
	var size BackupSize
	root := c.Library.Root
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err = ctx.Err(); err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if path == root {
			if !info.IsDir() {
				return fmt.Errorf("Nem mappa: %s", root)
			}
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		entry := backupEntry{path: path, name: filepath.ToSlash(rel), info: info}
		if info.IsDir() {
			entry.name += "/"
		} else {
			size.Files++
			size.Bytes += info.Size()
			state := availability(path, info)
			if !backupFileMode(info.Mode(), state) {
				return fmt.Errorf("Nem menthető fájl vagy hivatkozás: %s", path)
			}
			entry.cloud = state == cloud
			if entry.cloud {
				size.CloudFiles++
				size.CloudBytes += info.Size()
			}
		}
		// Most music formats are compressed already. Allow for both ZIP headers.
		size.Estimate += int64(2*len(entry.name) + 160)
		entries = append(entries, entry)
		return nil
	})
	size.Estimate += size.Bytes + 22
	return entries, size, err
}

func (c *Catalog) BackupSize(ctx context.Context) (BackupSize, error) {
	_, size, err := c.backupEntries(ctx)
	return size, err
}

func (e backupEntry) write(ctx context.Context, z *zip.Writer) error {
	h, err := zip.FileInfoHeader(e.info)
	if err != nil {
		return err
	}
	h.Name = e.name
	if e.info.IsDir() {
		_, err = z.CreateHeader(h)
		return err
	}
	f, err := os.Open(e.path)
	if err != nil {
		return err
	}
	defer f.Close()
	if e.cloud || availability(e.path, nil) == cloud {
		if err = readEntireFile(ctx, f, e.info.Size()); err != nil {
			return err
		}
		if _, err = f.Seek(0, io.SeekStart); err != nil {
			return err
		}
	}
	h.Method = zip.Deflate
	dst, err := z.CreateHeader(h)
	if err != nil {
		return err
	}
	count, err := io.Copy(dst, contextReader{ctx, f})
	if err != nil {
		return err
	}
	now, err := f.Stat()
	if err != nil {
		return err
	}
	if count != e.info.Size() || !now.ModTime().Equal(e.info.ModTime()) {
		return fmt.Errorf("Időközben megváltozott: %s", e.path)
	}
	return nil
}

// Reuse the compressor dictionaries across small files.
var backupCompressors sync.Pool

type backupCompressor struct{ *flate.Writer }

func (w backupCompressor) Close() error {
	err := w.Writer.Close()
	w.Reset(io.Discard)
	backupCompressors.Put(w.Writer)
	return err
}

func backupWriter(dst io.Writer) *zip.Writer {
	z := zip.NewWriter(dst)
	z.RegisterCompressor(zip.Deflate, func(w io.Writer) (io.WriteCloser, error) {
		compressor, _ := backupCompressors.Get().(*flate.Writer)
		if compressor == nil {
			compressor, _ = flate.NewWriter(w, flate.BestCompression)
		} else {
			compressor.Reset(w)
		}
		return backupCompressor{compressor}, nil
	})
	return z
}

func writeBackup(ctx context.Context, dst io.Writer, entries []backupEntry, workers int, progress func(int, int)) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	archive := backupWriter(dst)
	var mu sync.Mutex
	// Compress normal tracks independently. Stream oversized entries directly
	// into the ZIP64 writer so memory never scales with the largest file.
	results := runWorkers(entries, min(workers, runtime.GOMAXPROCS(0), 6), func(e backupEntry) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if e.info.IsDir() || e.info.Size() > 32<<20 {
			mu.Lock()
			defer mu.Unlock()
			if err := ctx.Err(); err != nil {
				return err
			}
			return e.write(ctx, archive)
		}
		var buf bytes.Buffer
		// Avoid repeated buffer doubling for already compressed audio.
		buf.Grow(int(e.info.Size()+e.info.Size()/1000) + 512)
		z := backupWriter(&buf)
		if err := e.write(ctx, z); err != nil {
			return err
		}
		if err := z.Close(); err != nil {
			return err
		}
		one, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
		if err != nil {
			return err
		}
		mu.Lock()
		defer mu.Unlock()
		if err = ctx.Err(); err != nil {
			return err
		}
		return archive.Copy(one.File[0])
	})
	var failure error
	last := time.Now()
	for i := range entries {
		if err := <-results; err != nil && failure == nil {
			failure = err
			cancel()
		}
		if failure == nil && (time.Since(last) > 200*time.Millisecond || i+1 == len(entries)) {
			progress(i+1, len(entries))
			last = time.Now()
		}
	}
	if failure != nil {
		return failure
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return archive.Close()
}

func (c *Catalog) Backup(ctx context.Context, dir string, workers int, progress func(int, int)) (status BackupStatus, err error) {
	root, err := filepath.EvalSymlinks(c.Library.Root)
	if err != nil {
		return status, err
	}
	dest, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return status, err
	}
	if rel, e := filepath.Rel(root, dest); e == nil && filepath.IsLocal(rel) {
		return status, errors.New("A mentéshez válassz a gyűjteményen kívüli mappát.")
	}
	entries, _, err := c.backupEntries(ctx)
	if err != nil {
		return status, err
	}
	f, err := os.CreateTemp(dest, ".itsMyMusic-backup-*.tmp")
	if err != nil {
		return status, err
	}
	defer func() {
		if status.Path == "" {
			err = errors.Join(err, recycle(f.Name()))
		}
	}()
	err = writeBackup(ctx, f, entries, workers, progress)
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return status, err
	}
	if err = ctx.Err(); err != nil {
		return status, err
	}
	// Do not report a complete backup if a sync client changed the tree.
	current, _, err := c.backupEntries(ctx)
	if err != nil {
		return status, err
	}
	if len(current) != len(entries) {
		return status, fmt.Errorf("Időközben megváltozott: %s", root)
	}
	for i, e := range entries {
		other := current[i]
		if other.name != e.name || (!e.info.IsDir() && (other.info.Size() != e.info.Size() || !other.info.ModTime().Equal(e.info.ModTime()))) {
			return status, fmt.Errorf("Időközben megváltozott: %s", e.path)
		}
	}
	if err = ctx.Err(); err != nil {
		return status, err
	}
	now := time.Now()
	name := strings.Trim(filepath.Base(root), ":\\/ .")
	if name == "" {
		name = "itsMyMusic"
	}
	path := filepath.Join(dest, name+"_"+now.Format("2006-01-02_15-04-05.000")+".zip")
	if err = moveNew(f.Name(), path); err != nil {
		return status, err
	}
	status = BackupStatus{Path: path, Completed: now.UnixMilli()}
	file, history, saveErr := backupHistory()
	if saveErr == nil {
		history[flagKey(c.Library.Root)] = status
		data, e := json.MarshalIndent(history, "", "  ")
		saveErr = e
		if saveErr == nil {
			saveErr = writeConfig(file, data)
		}
	}
	if saveErr != nil {
		status.Warning = saveErr.Error()
	}
	return status, nil
}
