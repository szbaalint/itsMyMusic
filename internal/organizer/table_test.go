package organizer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTable(t *testing.T) {
	for b, want := range map[int64]string{0: "0,00 KB", 1536: "1,50 KB", 1048576: "1,00 MB", 1234567: "1,18 MB"} {
		if got := fileSize(b); got != want {
			t.Errorf("%d: %s", b, got)
		}
	}
	dir := t.TempDir()
	name := strings.Repeat("Élő ", 15) + "zene.flac"
	if err := os.WriteFile(filepath.Join(dir, name), make([]byte, 1536), 0644); err != nil {
		t.Fatal(err)
	}
	root, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, width := range []int{50, 80, 120} {
		c := tableColumns(width)
		file, _ := c.row(root.children[0])
		folder, _ := c.row(root)
		if !strings.HasPrefix(folder, "D ") || strings.Contains(folder, "KB") || !strings.HasSuffix(file, " flac") || !strings.Contains(file, "1,50 KB") {
			t.Fatal(folder, file)
		}
		for _, line := range []string{c.header()[2:], file, folder} {
			if utf8.RuneCountInString(line) > width-3 {
				t.Fatal(line)
			}
		}
		pos := c.kind + c.name + c.size + 3
		if string([]rune(file)[pos:pos+10]) != root.children[0].info.ModTime().Local().Format("2006-01-02") {
			t.Fatal(file)
		}
	}
}
