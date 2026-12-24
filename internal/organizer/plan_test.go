package organizer

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"itsMyMusic/internal/metadata"
)

func TestTargetNames(t *testing.T) {
	for _, tc := range []struct {
		tags      metadata.Tags
		ext, want string
	}{
		{metadata.Tags{Artist: "Zyce", Title: "ZYCE – Spirits (Zyce Remix)"}, ".mp3", "Zyce/Unknown Album/Zyce - Spirits (Zyce Remix).mp3"},
		{metadata.Tags{Artist: "Zyce", Title: "Spirits"}, ".mp3", "Zyce/Unknown Album/Zyce - Spirits.mp3"},
		{metadata.Tags{Artist: "Zyce", AlbumArtist: "VA", Title: "Spirits", TrackNumber: 2, Year: "2017", CatalogNumber: "ABC"}, ".flac", "Zyce/Unknown Album/02. Zyce - Spirits.flac"},
		{metadata.Tags{Artist: "Zyce", Album: "Live", Title: "Spirits"}, ".mp3", "Zyce/Live/Zyce - Spirits.mp3"},
		{metadata.Tags{Artist: "Zyce", AlbumArtist: "Various Artists", Album: "Live", CatalogNumber: "XYZ", Year: "0000", Title: "Spirits"}, ".mp3", "Various Artists/[XYZ] Live/Zyce - Spirits.mp3"},
		{metadata.Tags{AlbumArtist: "Various Artists", Artist: "TiM TASTE", Album: "AlpaKa MuziK 2022 Re:Transmissions", CatalogNumber: "ALPAK055", Year: "2023", TrackNumber: 2, Title: "Compete"}, ".flac", "Various Artists/[ALPAK055] AlpaKa MuziK 2022 Re：Transmissions (2023)/02. TiM TASTE - Compete.flac"},
		{metadata.Tags{Artist: "Pythius", Album: "Abandon", CatalogNumber: "BLCKTNL012", Year: "2014", TrackNumber: 1, Title: "Air Raid"}, ".flac", "Pythius/[BLCKTNL012] Abandon (2014)/01. Pythius - Air Raid.flac"},
		{metadata.Tags{Artist: "Zyce", Album: "Ash968 Presents Psy World Vol. 2", Year: "2017", TrackNumber: 1, Title: "Spirits (Inner Sphere Remix)"}, ".mp3", "Zyce/Ash968 Presents Psy World Vol. 2 (2017)/01. Zyce - Spirits (Inner Sphere Remix).mp3"},
		{metadata.Tags{Artist: "DJ", Album: "Album", Title: "Track", CatalogNumber: "[BLZ1234]"}, ".flac", "DJ/[BLZ1234] Album/DJ - Track.flac"},
		{metadata.Tags{Artist: "DJ", Album: "Album", Title: "Track", CatalogNumber: " [[ BLZ1234 ]] "}, ".flac", "DJ/[BLZ1234] Album/DJ - Track.flac"},
		{metadata.Tags{Artist: "DJ", Album: "Album", Title: "Track", CatalogNumber: "[]"}, ".flac", "DJ/Album/DJ - Track.flac"},
	} {
		got, reason := targetName(tc.tags, tc.ext)
		if got != filepath.FromSlash(tc.want) || reason != "" {
			t.Errorf("%s: %s", got, reason)
		}
	}
	if _, reason := targetName(metadata.Tags{}, ".mp3"); reason == "" {
		t.Fatal("missing tags accepted")
	}
}

func sampleTrack(t *testing.T, path string) []byte {
	t.Helper()
	var frames string
	for _, field := range []string{"TPE1Artist", "TPE2VA", "TIT2Title", "TALBAlbum", "TRCK2/9", "TYER2023", "TXXXCATALOGNUMBER\x00ABC"} {
		frames += field[:4] + "\x00\x00\x00" + string(rune(len(field)-3)) + "\x00\x00\x00" + field[4:]
	}
	data := []byte("ID3\x03\x00\x00\x00\x00" + string(rune(len(frames)/128)) + string(rune(len(frames)%128)) + frames)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return data
}

func previewRoot(t *testing.T, root string) *Plan {
	t.Helper()
	c, err := ScanCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	p, err := c.PlanFolders([]int{0})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPlanAndMove(t *testing.T) {
	dir := t.TempDir()
	from := filepath.Join(dir, "old.mp3")
	original := sampleTrack(t, from)
	sub := filepath.Join(dir, "unselected")
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	sampleTrack(t, filepath.Join(sub, "other.mp3"))
	p := previewRoot(t, dir)
	want := filepath.Join("VA", "[ABC] Album (2023)", "02. Artist - Title.mp3")
	if p.Count != 1 || len(p.Items) != 1 || p.Items[0].Target != want {
		t.Fatalf("%+v", p)
	}
	if _, err := os.Stat(filepath.Join(dir, "VA")); !os.IsNotExist(err) {
		t.Fatal("preview created a directory")
	}
	if data, err := os.ReadFile(from); err != nil || !bytes.Equal(data, original) {
		t.Fatal("preview modified source")
	}
	if r := p.Apply(); r.Moved != 1 || r.Error != "" {
		t.Fatal(r)
	}
	if data, err := os.ReadFile(filepath.Join(dir, want)); err != nil || !bytes.Equal(data, original) {
		t.Fatal("file changed")
	}
	if _, err := os.Stat(from); !os.IsNotExist(err) {
		t.Fatal("source still present")
	}
	if _, err := os.Stat(filepath.Join(sub, "other.mp3")); err != nil {
		t.Fatal(err)
	}
}

func TestConflictingTargets(t *testing.T) {
	dir := t.TempDir()
	sampleTrack(t, filepath.Join(dir, "a.mp3"))
	sampleTrack(t, filepath.Join(dir, "b.mp3"))
	p := previewRoot(t, dir)
	if p.Count != 0 || len(p.Items) != 2 || !strings.Contains(p.Items[0].Reason, "azonos") || p.Items[1].Reason == "" {
		t.Fatal(p)
	}
}

func TestStalePlan(t *testing.T) {
	for _, change := range []string{"source", "destination", "link"} {
		t.Run(change, func(t *testing.T) {
			dir := t.TempDir()
			from := filepath.Join(dir, "old.mp3")
			sampleTrack(t, from)
			p := previewRoot(t, dir)
			if p.Count != 1 {
				t.Fatal(p)
			}
			dest := filepath.Join(dir, p.Items[0].Target)
			switch change {
			case "source":
				if err := os.WriteFile(from, []byte("changed"), 0600); err != nil {
					t.Fatal(err)
				}
			case "destination":
				if err := os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(dest, []byte("keep"), 0600); err != nil {
					t.Fatal(err)
				}
			case "link":
				if err := os.Symlink(t.TempDir(), filepath.Join(dir, "VA")); err != nil {
					t.Skip(err)
				}
			}
			if r := p.Apply(); r.Error == "" || r.Moved != 0 {
				t.Fatal(r)
			}
			if _, err := os.Stat(from); err != nil {
				t.Fatal(err)
			}
			if change == "destination" {
				if data, err := os.ReadFile(dest); err != nil || string(data) != "keep" {
					t.Fatal("overwritten")
				}
			}
		})
	}
}

func TestFLACPlan(t *testing.T) {
	dir := t.TempDir()
	fields := []string{"ARTIST=TiM TASTE", "ALBUMARTIST=Various Artists", "ALBUM=AlpaKa MuziK 2022 Re:Transmissions", "TITLE=Compete", "DATE=2023-02-01", "CATALOG_NUMBER=ALPAK055", "TRACKNUMBER=02/16"}
	block := binary.LittleEndian.AppendUint32(nil, 0)
	block = binary.LittleEndian.AppendUint32(block, uint32(len(fields)))
	for _, field := range fields {
		block = binary.LittleEndian.AppendUint32(block, uint32(len(field)))
		block = append(block, field...)
	}
	data := append([]byte("fLaC\x00\x00\x00\x22"), make([]byte, 34)...)
	data = binary.BigEndian.AppendUint32(data, 0x84000000|uint32(len(block)))
	if err := os.WriteFile(filepath.Join(dir, "example.flac"), append(data, block...), 0600); err != nil {
		t.Fatal(err)
	}
	p := previewRoot(t, dir)
	if p.Count != 1 || p.Items[0].Target != filepath.FromSlash("Various Artists/[ALPAK055] AlpaKa MuziK 2022 Re：Transmissions (2023)/02. TiM TASTE - Compete.flac") {
		t.Fatal(p)
	}
}

func TestPlanSkipsCloud(t *testing.T) {
	oldProbe, oldReader := availability, readResident
	t.Cleanup(func() { availability, readResident = oldProbe, oldReader })
	availability = func(string, os.FileInfo) string { return cloud }
	readResident = func(string) (metadata.Tags, error) { t.Fatal("cloud file opened"); return metadata.Tags{}, nil }
	dir := t.TempDir()
	sampleTrack(t, filepath.Join(dir, "cloud.mp3"))
	p := previewRoot(t, dir)
	if p.Count != 0 || len(p.Items) != 1 || !strings.Contains(p.Items[0].Reason, cloud) {
		t.Fatal(p)
	}
}

func TestCollectionPlan(t *testing.T) {
	for _, folder := range []string{"", "Kislemezek"} {
		root := t.TempDir()
		original := sampleTrack(t, filepath.Join(root, "old.mp3"))
		c, err := ScanCatalog(root)
		if err != nil {
			t.Fatal(err)
		}
		p, err := c.PlanCollection([]int{0}, folder)
		if err != nil {
			t.Fatal(err)
		}
		want := filepath.Join(folder, "Artist", "02. Artist - Title.mp3")
		if p.Count != 1 || p.Items[0].Target != want {
			t.Fatal(p)
		}
		if err := p.Retarget(false, "", true, true); err != nil || p.Items[0].Target != filepath.Join("VA", "[ABC] Album (2023)", "02. Artist - Title.mp3") {
			t.Fatal(p, err)
		}
		if err := p.Retarget(true, "../bad", true, false); err == nil || p.Collection {
			t.Fatal("invalid folder accepted")
		}
		if err := p.Retarget(true, folder, true, false); err != nil || p.Items[0].Target != want {
			t.Fatal(p, err)
		}
		if entries, err := os.ReadDir(root); err != nil || len(entries) != 1 {
			t.Fatal("preview touched disk", err)
		}
		if result := p.Apply(); result.Moved != 1 {
			t.Fatal(result)
		}
		if data, err := os.ReadFile(filepath.Join(root, want)); err != nil || !bytes.Equal(data, original) {
			t.Fatal("album tags not preserved", err)
		}
	}
	for _, bad := range []string{"..", ".", "a/b", `a\b`, "xyz.", "D:", "bad?"} {
		if ValidateCollectionFolder(bad) == nil {
			t.Error(bad)
		}
	}
}

func TestUngroupedLayout(t *testing.T) {
	root := t.TempDir()
	original := sampleTrack(t, filepath.Join(root, "old.mp3"))
	c, err := ScanCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	p, err := c.PlanLayout([]int{0}, false, "", false, true)
	const file = "02. Artist - Title.mp3"
	if err != nil || p.GroupByArtist || p.Items[0].Target != filepath.Join("[ABC] Album (2023)", file) {
		t.Fatal(p, err)
	}
	if err = p.Retarget(true, "Mix", true, true); err != nil || p.Items[0].Target != filepath.Join("Mix", "Artist", "[ABC] Album (2023)", file) {
		t.Fatal(p, err)
	}
	if err = p.Retarget(false, "", true, false); err != nil || p.Items[0].Target != filepath.Join("Artist", file) {
		t.Fatal(p, err)
	}
	if err = p.Retarget(true, "Mix", false, false); err != nil || p.Items[0].Target != filepath.Join("Mix", file) {
		t.Fatal(p, err)
	}
	if err = p.Retarget(true, "", false, false); err != nil || p.Items[0].Target != file {
		t.Fatal(p, err)
	}
	if result := p.Apply(); result.Moved != 1 {
		t.Fatal(result)
	}
	if data, err := os.ReadFile(filepath.Join(root, file)); err != nil || !bytes.Equal(data, original) {
		t.Fatal(err)
	}
}
