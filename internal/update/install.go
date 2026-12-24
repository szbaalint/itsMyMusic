package update

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Install only starts the installer. The caller exits after launch succeeds.
func Install(ctx context.Context, address, current string, launch func(string) error) error {
	r, err := latestRelease(ctx, address, current)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 5 * time.Minute, CheckRedirect: githubRedirect}
	return install(ctx, client, address, r, launch)
}

func githubRedirect(req *http.Request, via []*http.Request) error {
	if len(via) < 5 && req.URL.Scheme == "https" && req.URL.User == nil {
		switch req.URL.Host {
		case "github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com":
			return nil
		}
	}
	return http.ErrUseLastResponse
}

func install(ctx context.Context, client *http.Client, address string, r release, launch func(string) error) error {
	if r.Version == "" {
		return fmt.Errorf("Nincs elérhető újabb verzió.")
	}
	name := "itsMyMusic-" + r.Version + "-Setup.exe"
	var setup asset
	for _, a := range r.Assets {
		if a.Name == name {
			setup = a
			break
		}
	}
	if setup.Size <= 0 || setup.Size > 256<<20 || !strings.HasPrefix(setup.Digest, "sha256:") {
		return fmt.Errorf("A(z) %s kiadáshoz nincs ellenőrizhető telepítő.", r.Version)
	}
	url := strings.TrimSuffix(address, "/") + "/download/" + r.Tag + "/" + name
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("A telepítő letöltése sikertelen.")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("A telepítő letöltése sikertelen (HTTP %d).", resp.StatusCode)
	}
	dir, err := os.MkdirTemp("", "itsMyMusic-update-")
	if err != nil {
		return err
	}
	started := false
	defer func() {
		if !started {
			os.RemoveAll(dir)
		}
	}()
	path := filepath.Join(dir, name)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	hash := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(file, hash), io.LimitReader(resp.Body, setup.Size+1))
	closeErr := file.Close()
	if copyErr != nil || closeErr != nil || n != setup.Size || fmt.Sprintf("sha256:%x", hash.Sum(nil)) != setup.Digest {
		return fmt.Errorf("A letöltött telepítő hiányos vagy sérült.")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := launch(path); err != nil {
		return fmt.Errorf("A telepítő nem indult el: %w", err)
	}
	started = true
	return nil
}
