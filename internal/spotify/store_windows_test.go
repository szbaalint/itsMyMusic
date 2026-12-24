package spotify

import (
	"bytes"
	"os"
	"testing"
)

func TestWindowsTokenStorage(t *testing.T) {
	t.Setenv("LocalAppData", t.TempDir())
	store := WindowsStore{}
	want := credentials{testID, "mock-refresh-token-only-for-tests"}
	if err := store.Save(want); err != nil {
		t.Fatal(err)
	}
	path, err := tokenPath()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil || bytes.Contains(raw, []byte(want.Refresh)) {
		t.Fatal("unprotected refresh token", err)
	}
	if got, err := store.Load(); err != nil || got != want {
		t.Fatal("failed to restore", err)
	}
	if err = store.Clear(); err != nil {
		t.Fatal(err)
	}
	if got, err := store.Load(); err != nil || got.Refresh != "" {
		t.Fatal("failed to clear", err)
	}
}
