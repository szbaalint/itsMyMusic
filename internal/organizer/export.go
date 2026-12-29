package organizer

import (
	"bytes"
	"crypto/rand"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type ExportTrack struct {
	ID            int
	Artist, Title string
}

type exportItem struct {
	ExportTrack
	path string
}

// Reserve names exclusively, including on removable drives without hard links.
func createExportFile(dir, name string) (*os.File, error) {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for n := 1; ; n++ {
		candidate := name
		if n > 1 {
			candidate = fmt.Sprintf("%s (%d)%s", base, n, ext)
		}
		f, err := os.OpenFile(filepath.Join(dir, candidate), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0666)
		if !errors.Is(err, os.ErrExist) {
			return f, err
		}
	}
}

func copyExportTrack(src string, dst *os.File) error {
	in, err := os.Open(src)
	if err == nil {
		defer in.Close()
		_, err = io.Copy(dst, in)
	}
	return errors.Join(err, dst.Close())
}

func (c *Catalog) ExportPlaylist(dir, id, format string, copyFiles bool, tracks []ExportTrack, confirm func(string) (bool, error)) (result string, exportErr error) {
	if (format != "m3u" && format != "nml") || len(tracks) == 0 {
		return "", errors.New("Érvénytelen exportbeállítások")
	}
	lists, err := Playlists()
	if err != nil {
		return "", err
	}
	var name string
	members := map[string]bool{}
	for _, list := range lists {
		if list.ID == id {
			name = list.Name
			for _, path := range list.Tracks {
				members[flagKey(path)] = true
			}
			break
		}
	}
	items := make([]exportItem, len(tracks))
	for i, t := range tracks {
		path, err := c.trackPath(t.ID)
		if err != nil || !members[flagKey(path)] {
			return "", errors.New("A lista megváltozott. Nyisd meg újra az exportáláshoz.")
		}
		info, err := os.Stat(path)
		if err != nil {
			return "", err
		}
		if !info.Mode().IsRegular() || (copyFiles && availability(path, info) == cloud) {
			return "", fmt.Errorf("Nem elérhető helyi fájl: %s", path)
		}
		items[i] = exportItem{t, path}
	}
	base := strings.TrimRight(strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"/\|?*`, r) || r < 32 {
			return '_'
		}
		return r
	}, name), " .")
	if base == "" || !filepath.IsLocal(base) {
		base = "Playlist"
	}
	target := filepath.Join(dir, base+"."+format)
	original, err := os.Lstat(target)
	if err == nil {
		if !original.Mode().IsRegular() {
			return "", fmt.Errorf("Nem írható felül: %s", target)
		}
		ok, err := confirm(target)
		if err != nil || !ok {
			return "", err
		}
	} else if !os.IsNotExist(err) {
		return "", err
	}
	var created []string
	defer func() {
		if exportErr != nil {
			for _, path := range created {
				if err := recycle(path); err != nil {
					exportErr = errors.Join(exportErr, err)
				}
			}
		}
	}()
	if copyFiles {
		for i, item := range items {
			dst, err := createExportFile(dir, filepath.Base(item.path))
			if err != nil {
				return "", err
			}
			created = append(created, dst.Name())
			if err = copyExportTrack(item.path, dst); err != nil {
				return "", err
			}
			items[i].path = dst.Name()
		}
	}
	var data bytes.Buffer
	if format == "nml" {
		if err = writeNML(&data, name, items); err != nil {
			return "", err
		}
	} else {
		data.WriteString("#EXTM3U\r\n")
		for _, item := range items {
			path := item.path
			if copyFiles {
				path = filepath.Base(path)
				if strings.HasPrefix(path, "#") {
					path = `.\` + path
				}
			}
			data.WriteString(path + "\r\n")
		}
	}
	// Finish writing on the destination volume before retiring the old list.
	out, err := os.CreateTemp(dir, ".itsMyMusic-*.tmp")
	if err != nil {
		return "", err
	}
	created = append(created, out.Name())
	_, err = data.WriteTo(out)
	if err = errors.Join(err, out.Close()); err != nil {
		return "", err
	}
	if original != nil {
		current, err := os.Lstat(target)
		if err != nil {
			return "", err
		}
		if !os.SameFile(original, current) || original.Size() != current.Size() || !original.ModTime().Equal(current.ModTime()) {
			return "", fmt.Errorf("Időközben megváltozott: %s", target)
		}
		if err = recycle(target); err != nil {
			return "", err
		}
	}
	if err = moveNew(out.Name(), target); err != nil {
		return "", err
	}
	return target, nil
}

func xmlAttr(s string) string {
	var b strings.Builder
	xml.EscapeText(&b, []byte(s))
	return b.String()
}

// Traktor separates directory components with /: and keys tracks by volume + DIR + FILE.
func nmlLocation(path string) (string, string, string) {
	volume := filepath.VolumeName(path)
	dir, file := filepath.Split(strings.TrimPrefix(path, volume))
	return volume, strings.ReplaceAll(filepath.ToSlash(dir), "/", "/:"), file
}

func writeNML(b *bytes.Buffer, name string, items []exportItem) error {
	var uuid [16]byte
	if _, err := rand.Read(uuid[:]); err != nil {
		return err
	}
	b.WriteString(xml.Header)
	fmt.Fprintf(b, `<NML VERSION="19">
<HEAD COMPANY="www.native-instruments.com" PROGRAM="Traktor"/>
<COLLECTION ENTRIES="%d">
`, len(items))
	var keys strings.Builder
	for _, item := range items {
		volume, dir, file := nmlLocation(item.path)
		title := item.Title
		if title == "" {
			title = strings.TrimSuffix(file, filepath.Ext(file))
		}
		fmt.Fprintf(b, `<ENTRY TITLE="%s" ARTIST="%s"><LOCATION DIR="%s" FILE="%s" VOLUME="%s"/></ENTRY>
`, xmlAttr(title), xmlAttr(item.Artist), xmlAttr(dir), xmlAttr(file), xmlAttr(volume))
		fmt.Fprintf(&keys, `<ENTRY><PRIMARYKEY TYPE="TRACK" KEY="%s"/></ENTRY>
`, xmlAttr(volume+dir+file))
	}
	fmt.Fprintf(b, `</COLLECTION>
<PLAYLISTS><NODE TYPE="FOLDER" NAME="$ROOT"><SUBNODES COUNT="1">
<NODE TYPE="PLAYLIST" NAME="%s"><PLAYLIST ENTRIES="%d" TYPE="LIST" UUID="%X">
%s</PLAYLIST></NODE></SUBNODES></NODE></PLAYLISTS>
</NML>
`, xmlAttr(name), len(items), uuid, keys.String())
	return nil
}
