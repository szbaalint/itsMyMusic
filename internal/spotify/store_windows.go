package spotify

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Keep the encrypted refresh token on this PC, outside the movable Home and logs.
type WindowsStore struct{}

func tokenPath() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, "itsMyMusic", "spotify.dpapi")
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		return path, err
	}
	legacy := filepath.Join(dir, "MusicOrganizer", "spotify.dpapi")
	if _, err := os.Stat(legacy); os.IsNotExist(err) {
		return path, nil
	} else if err != nil {
		return "", err
	}
	// Move the protected token so signing out cannot revive a legacy copy.
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return "", err
	}
	return path, os.Rename(legacy, path)
}

func protect(data []byte, encrypt bool) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("Üres Spotify-hitelesítési adat.")
	}
	in := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var out windows.DataBlob
	var err error
	const noUI = 1
	if encrypt {
		err = windows.CryptProtectData(&in, nil, nil, 0, nil, noUI, &out)
	} else {
		err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, noUI, &out)
	}
	if err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	buf := unsafe.Slice(out.Data, out.Size)
	defer clear(buf)
	return append([]byte(nil), buf...), nil
}

func (WindowsStore) Load() (credentials, error) {
	var cred credentials
	path, err := tokenPath()
	if err != nil {
		return cred, err
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return cred, nil
	}
	if err != nil {
		return cred, err
	}
	raw, err := protect(data, false)
	if err != nil {
		return cred, err
	}
	defer clear(raw)
	err = json.Unmarshal(raw, &cred)
	return cred, err
}

func (WindowsStore) Save(cred credentials) error {
	path, err := tokenPath()
	if err != nil {
		return err
	}
	raw, err := json.Marshal(cred)
	if err != nil {
		return err
	}
	defer clear(raw)
	data, err := protect(raw, true)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "spotify-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), path)
}

func (WindowsStore) Clear() error {
	path, err := tokenPath()
	if err != nil {
		return err
	}
	err = os.Remove(path)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
