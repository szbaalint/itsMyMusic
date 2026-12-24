package metadata

import "testing"

func TestSuggestions(t *testing.T) {
	cases := []struct {
		filename, folder, parent string
		existing                 Tags
		want                     map[string]string
	}{
		{"02. TiM TASTE - Compete.flac", "AlpaKa MuziK 2022 Re：Transmissions [ALPAK055] (2023)", "Various Artists", Tags{}, map[string]string{
			"Artist": "TiM TASTE", "Title": "Compete", "AlbumArtist": "Various Artists", "Album": "AlpaKa MuziK 2022 Re：Transmissions", "CatalogNumber": "ALPAK055", "Year": "2023", "TrackNumber": "2"}},
		{"01 - Air Raid.mp3", "Pythius - Abandon (BLCKTNL012) 2014", "", Tags{}, map[string]string{
			"Artist": "Pythius", "Title": "Air Raid", "AlbumArtist": "Pythius", "Album": "Abandon", "CatalogNumber": "BLCKTNL012", "Year": "2014", "TrackNumber": "1"}},
		{"50 Cent - Song - Remix.flac", "Music", "", Tags{}, map[string]string{"Artist": "50 Cent", "AlbumArtist": "50 Cent", "Title": "Song - Remix"}},
		{"03. Éva – Dal (Live).mp3", "Éva - 2017 - Album [ABC-12]", "", Tags{Artist: "Other", Year: "2005", AlbumArtist: "Other", TrackNumber: 8, Album: "Existing"}, map[string]string{"Title": "Dal (Live)", "CatalogNumber": "ABC-12"}},
		{"01. Track.flac", "Compilation (2018)", "Various Artists", Tags{Year: "1"}, map[string]string{"Title": "Track", "TrackNumber": "1", "AlbumArtist": "Various Artists", "Album": "Compilation", "Year": "2018"}},
		{"Guest - Name.mp3", "Music", "", Tags{Artist: "Original", Title: "Name"}, map[string]string{"AlbumArtist": "Original"}},
		{"Guest - Name.mp3", "Music", "", Tags{Artist: "Original", Title: "Name", AlbumArtist: "Various Artists"}, map[string]string{}},
		{"Zyce - Zyce - Spirits.mp3", "Music", "", Tags{}, map[string]string{"Artist": "Zyce", "AlbumArtist": "Zyce", "Title": "Spirits"}},
		{"test.mp3", "Music", "", Tags{Artist: "Zyce", AlbumArtist: "VA", Title: "Other - Track (Zyce Remix)"}, map[string]string{}},
		{"unknown.mp3", "Music", "", Tags{}, map[string]string{}},
	}
	for _, tc := range cases {
		t.Run(tc.filename, func(t *testing.T) {
			got := Suggest(tc.existing, tc.filename, tc.folder, tc.parent)
			if len(got) != len(tc.want) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
			for key, value := range tc.want {
				if got[key].Value != value || got[key].Source == "" {
					t.Errorf("%s: got %+v, want %s", key, got[key], value)
				}
			}
		})
	}
}

func TestCatalogNumberInsideLabel(t *testing.T) {
	a, b, y, c := parseRelease("(2009) Super8 & Tab - Irufushi (Anjunabeats [ANJ139D])")
	if a != "Super8 & Tab" || b != "Irufushi" || y != "2009" || c != "ANJ139D" {
		t.Fatal(a, b, y, c)
	}
}

func TestMixAlbumArtist(t *testing.T) {
	const release = "[1999] VA - INCredible Sound of Drum'n'Bass Mixed by Goldie [FLAC 100]"
	for _, tc := range []struct{ folder, parent, want string }{
		{"CD1 [Spectrum]", release, "Goldie"},
		{release, "", "Goldie"},
		{"Disc 2", "VA - Mix (MIXED BY DJ A & B)", "DJ A & B"},
		{"CD1", "[1999] VA - Compilation", "Various Artists"},
		{"CD1", "Unknown Album", "Track Artist"},
		{"CD1", "Artist - Album", "Artist"},
	} {
		tags := Tags{Artist: "Track Artist", Title: "Track", Album: "Original", Year: "1999", CatalogNumber: "CAT1"}
		got := Suggest(tags, "Track.flac", tc.folder, tc.parent)
		if len(got) != 1 || got["AlbumArtist"].Value != tc.want {
			t.Errorf("%s: %+v", tc.parent, got)
		}
	}
	got := Suggest(Tags{AlbumArtist: "Explicit"}, "Track.flac", "CD1 [Spectrum]", release)
	if got["Artist"].Value != "" || got["AlbumArtist"].Value != "" {
		t.Fatal(got)
	}
}

func TestRestoreOriginalSuggestions(t *testing.T) {
	tags := Tags{Artist: "Zyce", Title: "Zyce - Spirits"}
	changes := Suggest(tags, "01. Zyce - Spirits.flac", "Music", "")
	if changes["Title"].Value != "Spirits" || changes["TrackNumber"].Value != "1" {
		t.Fatal(changes)
	}
	if err := tags.Edit(changes, "TrackNumber", ""); err != nil {
		t.Fatal(err)
	}
	if _, ok := changes["TrackNumber"]; ok {
		t.Fatal("automatic suggestion still present")
	}
	if err := tags.Edit(changes, "Title", "Manual"); err != nil {
		t.Fatal(err)
	}
	if err := tags.Edit(changes, "Title", tags.Title); err != nil {
		t.Fatal(err)
	}
	if _, ok := changes["Title"]; ok {
		t.Fatal("manual edit still present")
	}
	if changes["AlbumArtist"].Value != "Zyce" {
		t.Fatal("unrelated suggestion lost")
	}
}

func TestFilenameKey(t *testing.T) {
	for _, tc := range []struct{ name, key string }{
		{"01. Artist - Track [10A].flac", "10A"},
		{"2b - Artist - Track.mp3", "2B"},
		{"Artist - Track (12B).FLAC", "12B"},
		{"Artist - 08A - Track.mp3", "8A"},
		{"Artist - Track_1a.mp3", "1A"},
		{"Artist - Track.mp3", ""},
	} {
		got := Suggest(Tags{}, tc.name, "Music", "")
		if got["InitialKey"].Value != tc.key || got["Artist"].Value != "Artist" || got["Title"].Value != "Track" {
			t.Errorf("%s: %+v", tc.name, got)
		}
	}
	for _, name := range []string{"CAT10A", "13B", "0A", "12A3", "2Bpm", "2B - 10A", "É2B"} {
		if got := Suggest(Tags{}, "Artist - "+name+".flac", "Music", ""); got["InitialKey"].Value != "" {
			t.Error(name, got)
		}
	}
	got := Suggest(Tags{InitialKey: "Gm"}, "Artist - Track (2B).mp3", "Music", "")
	if _, ok := got["InitialKey"]; ok || got["Title"].Value != "Track" {
		t.Fatal(got)
	}
}

func TestFilenamePrefix(t *testing.T) {
	for key, want := range map[string]string{"10a": "10A", "3m": "10A", "B minor": "10A", "G♯ minor": "1A", "C♭ major": "1B", "1d": "8B", "Gm": "6A", "F#": "2B"} {
		tags := Tags{InitialKey: key, BPM: "135.00 BPM"}
		if got := tags.FilenamePrefix(); got != "["+want+"] [135BPM] " {
			t.Errorf("%s: %q", key, got)
		}
	}
	for _, tags := range []Tags{{BPM: "135"}, {InitialKey: "10A"}, {InitialKey: "10A", BPM: "0"}, {InitialKey: "?", BPM: "135"}} {
		if tags.FilenamePrefix() != "" {
			t.Fatal(tags)
		}
	}
	got := Suggest(Tags{}, "[10A] [135.5BPM] 02. Artist - Title.flac", "", "")
	if got["Artist"].Value != "Artist" || got["Title"].Value != "Title" || got["TrackNumber"].Value != "2" || got["InitialKey"].Value != "10A" {
		t.Fatal(got)
	}
}

func TestUnknownAlbumFolder(t *testing.T) {
	if _, ok := Suggest(Tags{}, "Artist - Title.mp3", "Unknown Album", "Artist")["Album"]; ok {
		t.Fatal("placeholder proposed as album tag")
	}
}
