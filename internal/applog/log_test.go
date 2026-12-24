package applog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSeparateLogs(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "logs")
	for range 2 {
		stop, err := open(dir)
		if err != nil {
			t.Fatal(err)
		}
		Info.Print("normal-event")
		Error.Print("failed-event")
		stop()
	}
	for name, want := range map[string]string{"info.log": "normal-event", "error.log": "failed-event"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || strings.Count(string(data), want) != 2 || strings.Count(string(data), "-event") != 2 {
			t.Fatal(name, string(data), err)
		}
	}
}
