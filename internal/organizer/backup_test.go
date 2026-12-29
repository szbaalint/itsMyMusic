package organizer

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBackupCollection(t *testing.T) {
	testPreferences(t)
	root, dest := t.TempDir(), t.TempDir()
	c, err := ScanCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	// Changes since opening the collection must appear in both preview and backup.
	if err = os.MkdirAll(filepath.Join(root, "Álbum", "empty"), 0700); err != nil {
		t.Fatal(err)
	}
	audio := filepath.Join(root, "Álbum", "track.mp3")
	track := sampleTrack(t, audio)
	cover := bytes.Repeat([]byte("cover"), 1024)
	if err = os.WriteFile(filepath.Join(root, "cover.jpg"), cover, 0600); err != nil {
		t.Fatal(err)
	}
	probe := availability
	defer func() { availability = probe }()
	availability = func(path string, info os.FileInfo) string {
		if path == audio {
			return cloud
		}
		return local
	}
	ctx := context.Background()
	size, err := c.BackupSize(ctx)
	if err != nil || size.Files != 2 || size.CloudFiles != 1 || size.CloudBytes != int64(len(track)) || size.Bytes != int64(len(track)+len(cover)) || size.Estimate < size.Bytes {
		t.Fatal(size, err)
	}
	if last, err := c.LastBackup(); err != nil || last.Completed != 0 {
		t.Fatal(last, err)
	}
	done := 0
	result, err := c.Backup(ctx, dest, 4, func(n, total int) { done = n })
	if err != nil || result.Warning != "" || result.Completed == 0 || done != 4 || !strings.HasSuffix(result.Path, ".zip") {
		t.Fatal(result, done, err)
	}
	z, err := zip.OpenReader(result.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	expected := map[string][]byte{"Álbum/": nil, "Álbum/empty/": nil, "Álbum/track.mp3": track, "cover.jpg": cover}
	for _, f := range z.File {
		want, ok := expected[f.Name]
		if !ok {
			t.Fatal(f.Name)
		}
		file, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(file)
		file.Close()
		if err != nil || !bytes.Equal(data, want) || (!f.FileInfo().IsDir() && f.Method != zip.Deflate) {
			t.Fatal(f.Name, err)
		}
		delete(expected, f.Name)
	}
	if len(expected) != 0 {
		t.Fatal(expected)
	}
	reopened, err := ScanCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if last, err := reopened.LastBackup(); err != nil || last != result {
		t.Fatal(last, err)
	}
	other := Catalog{Library: Library{Root: dest}}
	if last, err := other.LastBackup(); err != nil || last.Completed != 0 {
		t.Fatal(last, err)
	}
}

func TestBackupNeverPublishesIncompleteArchive(t *testing.T) {
	testPreferences(t)
	root, dest := t.TempDir(), t.TempDir()
	source := filepath.Join(root, "audio.mp3")
	sampleTrack(t, source)
	c, err := ScanCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err = c.Backup(ctx, root, 1, func(int, int) {}); err == nil {
		t.Fatal("recursive destination")
	}
	for _, mode := range []string{"cancel", "modified"} {
		ctx, cancel := context.WithCancel(ctx)
		_, err = c.Backup(ctx, dest, 1, func(int, int) {
			if mode == "cancel" {
				cancel()
			} else if e := os.WriteFile(source, []byte("changed"), 0600); e != nil {
				t.Fatal(e)
			}
		})
		cancel()
		if err == nil {
			t.Fatal(mode)
		}
		if files, err := os.ReadDir(dest); err != nil || len(files) != 0 {
			t.Fatal(files, err)
		}
		if last, err := c.LastBackup(); err != nil || last.Completed != 0 {
			t.Fatal(last, err)
		}
	}
}

func TestBackupPlaceholderModes(t *testing.T) {
	if !backupFileMode(os.ModeIrregular, cloud) || !backupFileMode(os.ModeIrregular, local) {
		t.Fatal("cloud placeholder should be accepted before and after download")
	}
	if backupFileMode(os.ModeIrregular, unknown) || backupFileMode(os.ModeSymlink, local) {
		t.Fatal("unsupported files must not be followed")
	}
}
