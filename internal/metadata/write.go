package metadata

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"go.senan.xyz/taglib"
)

var properties = map[string]string{
	"Artist": taglib.Artist, "Title": taglib.Title, "AlbumArtist": taglib.AlbumArtist,
	"Album": taglib.Album, "CatalogNumber": taglib.CatalogNumber,
	"BPM": taglib.BPM, "InitialKey": taglib.InitialKey, "Year": taglib.Date, "TrackNumber": taglib.TrackNumber,
}

// Do not require TagLib to open a known tagless PCM file before its first edit.
// After writing, always read the new tags back through TagLib.
func existingTags(path string) (map[string][]string, bool, error) {
	if strings.EqualFold(filepath.Ext(path), ".wav") {
		f, err := os.Open(path)
		if err != nil {
			return nil, false, err
		}
		w, err := ParseWave(f)
		f.Close()
		if err != nil {
			return nil, false, err
		}
		if w.plainPCM {
			return nil, false, nil
		}
	}
	return readProperties(path)
}

func readProperties(path string) (map[string][]string, bool, error) {
	raw, err := taglib.ReadTags(path)
	if err != nil && strings.EqualFold(filepath.Ext(path), ".wav") {
		if recovered, e := waveInfo(path, nil, nil); e == nil {
			return recovered, true, nil
		}
	}
	if err != nil && strings.Contains(err.Error(), "recovered by wazero") {
		// Do not show a WebAssembly stack trace as the reason.
		err = fmt.Errorf("A TagLib nem tudja feldolgozni a fájl címkéit.")
	}
	return raw, false, err
}

// TagLib can expose container-specific fields the lightweight reader misses.
func Supplement(path string, t *Tags) error {
	raw, _, err := existingTags(path)
	if err != nil {
		return err
	}
	applyProperties(raw, t)
	return nil
}

// Taggers often store 0 or 0000 instead of leaving a field empty.
func replaceable(field, value string) bool {
	value = strings.TrimSpace(value)
	switch field {
	case "TrackNumber":
		value, _, _ = strings.Cut(value, "/")
		return strings.Trim(value, "0 ") == ""
	case "Year":
		return strings.Trim(value, "0-") == "" || (len(value) < 4 && strings.Trim(value, "0123456789") == "")
	}
	return value == ""
}

func placeholders(key string, values []string) bool {
	field := map[string]string{taglib.TrackNumber: "TrackNumber", taglib.Date: "Year"}[key]
	return field != "" && !slices.ContainsFunc(values, func(v string) bool { return !replaceable(field, v) })
}

func applyProperties(raw map[string][]string, t *Tags) {
	first := func(key string) string {
		for _, v := range raw[key] {
			if value := cleanTag(v); value != "" {
				return value
			}
		}
		return ""
	}
	for key, out := range map[string]*string{"BPM": &t.BPM, "InitialKey": &t.InitialKey, "Artist": &t.Artist, "Title": &t.Title, "AlbumArtist": &t.AlbumArtist, "Album": &t.Album, "CatalogNumber": &t.CatalogNumber} {
		if *out == "" {
			*out = first(properties[key])
		}
	}
	for _, v := range raw[taglib.TrackNumber] {
		t.keepTrack = t.keepTrack || !replaceable("TrackNumber", v)
	}
	for _, v := range raw[taglib.Date] {
		t.keepYear = t.keepYear || !replaceable("Year", v)
	}
	if t.TrackNumber <= 0 {
		n, _, _ := strings.Cut(first(taglib.TrackNumber), "/")
		t.TrackNumber, _ = strconv.Atoi(n)
	}
	if date := first(taglib.Date); len(t.Year) != 4 && len(date) >= 4 && yearToken.MatchString(date[:4]) {
		t.Year = date[:4]
	}
}

// Edit updates the pending changes only. Restoring the original cancels a proposal.
func (t Tags) Edit(changes map[string]Suggestion, field, value string) error {
	value = strings.TrimSpace(value)
	original := map[string]string{
		"Artist": t.Artist, "Title": t.Title, "Album": t.Album, "AlbumArtist": t.AlbumArtist,
		"BPM": t.BPM, "InitialKey": t.InitialKey, "Year": t.Year, "CatalogNumber": t.CatalogNumber, "TrackNumber": "",
	}
	if t.TrackNumber > 0 {
		original["TrackNumber"] = strconv.Itoa(t.TrackNumber)
	}
	old, ok := original[field]
	if !ok || cleanTag(value) != value {
		return fmt.Errorf("Érvénytelen címkemező vagy érték")
	}
	if value != old && value != "" {
		switch field {
		case "BPM":
			value = strings.ReplaceAll(value, ",", ".")
			n, err := strconv.ParseFloat(value, 64)
			if err != nil || n <= 0 || strings.Trim(value, "0123456789.") != "" {
				return fmt.Errorf("A BPM pozitív szám legyen")
			}
		case "Year":
			n, err := strconv.Atoi(value)
			if len(value) != 4 || err != nil || n < 1000 {
				return fmt.Errorf("Az év négyjegyű szám legyen")
			}
		case "TrackNumber":
			n, err := strconv.ParseUint(value, 10, 31)
			if err != nil || n == 0 {
				return fmt.Errorf("A sorszám pozitív egész szám legyen")
			}
			value = strconv.FormatUint(n, 10)
		}
	}
	if value == "" && old != "" {
		return fmt.Errorf("Meglévő címke nem menthető üres értékkel")
	}
	if old == value {
		delete(changes, field)
	} else {
		changes[field] = Suggestion{Value: value, Source: "Kézi módosítás", manual: true}
	}
	return nil
}

// WriteSuggestions edits the reviewed path in place. Failures after writing
// cannot guarantee that the original file is unchanged.
func WriteSuggestions(path string, suggestions map[string]Suggestion, check func() error) error {
	before, useInfo, err := existingTags(path)
	if err != nil {
		return err
	}
	artist := suggestions["Artist"].Value
	if values := before[taglib.Artist]; len(values) > 0 && strings.TrimSpace(values[0]) != "" {
		artist = values[0]
	}
	changes := map[string][]string{}
	for field, suggestion := range suggestions {
		key := properties[field]
		if key == "" || strings.TrimSpace(suggestion.Value) == "" || strings.ContainsAny(suggestion.Value, "\x00\t\v\r\n") {
			return fmt.Errorf("Érvénytelen címke: %s", field)
		}
		if suggestion.manual {
			values := []string{suggestion.Value}
			if len(before[key]) > 0 {
				old := before[key][0]
				if field == "TrackNumber" {
					if _, total, ok := strings.Cut(old, "/"); ok {
						values[0] += "/" + total
					}
				}
				if field == "Year" && len(old) > 4 && old[4] == '-' {
					values[0] += old[4:]
				}
				values = append(values, before[key][1:]...)
			}
			changes[key] = values
			continue
		}
		for _, value := range before[key] {
			if field == "Title" && len(before[key]) == 1 && value != suggestion.Value && (CleanTitle(artist, value) == suggestion.Value || (suggestion.original != "" && cleanTag(value) == suggestion.original)) {
				continue
			}
			if !replaceable(field, value) {
				return fmt.Errorf("A(z) %s mező már tartalmaz adatot", key)
			}
		}
		value := suggestion.Value
		if field == "TrackNumber" && len(before[key]) > 0 {
			if _, total, _ := strings.Cut(before[key][0], "/"); strings.Trim(total, "0 ") != "" {
				value += "/" + total
			}
		}
		changes[key] = []string{value}
	}
	frames, err := fragileFrames(path, before, changes)
	if err != nil {
		return err
	}
	if err = check(); err != nil {
		return err
	}
	if useInfo {
		_, err = waveInfo(path, changes, check)
	} else {
		written := maps.Clone(changes)
		for key, value := range frames {
			written[key] = []string{reservedValue(value)}
		}
		err = taglib.WriteTags(path, written, 0)
		for key, value := range frames {
			if err == nil {
				err = restoreFrame(path, numberedFrames[key], value)
			}
		}
	}
	if err != nil {
		return fmt.Errorf("Írási hiba, ellenőrizd a fájlt: %w", err)
	}
	after, _, err := existingTags(path)
	if err != nil {
		return err
	}
	for k, values := range changes {
		if !slices.Equal(after[k], values) {
			return fmt.Errorf("Nem sikerült visszaolvasni: %s", k)
		}
	}
	for k, values := range before {
		if len(after[k]) == 0 && placeholders(k, values) {
			// TagLib may remove an empty value such as track 0.
			continue
		}
		if _, changed := changes[k]; !changed && !slices.Equal(after[k], values) {
			return fmt.Errorf("Megváltozott egy meglévő címke: %s", k)
		}
	}
	return nil
}
