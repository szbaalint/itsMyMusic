package metadata

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type Suggestion struct {
	Value, Source string
	manual        bool
	original      string
}

var (
	releaseTrack  = regexp.MustCompile(`^([0-9]{2,3})[ ._-]+(.+)$`)
	filenameToken = regexp.MustCompile(`[\pL\pN]+`)
	camelotKey    = regexp.MustCompile(`(?i)^(?:0?[1-9]|1[0-2])[ab]$`)
	mixedBy       = regexp.MustCompile(`(?i)\bmixed\s+by\s+([^()\[\]]+)`)
	discFolder    = regexp.MustCompile(`(?i)^(?:cd|disc|disk)[ ._-]*[0-9]+(?:$|[ ._–—(\[-])`)
	various       = regexp.MustCompile(`(?i)^(?:v\.?a\.?|various artists?)$`)
	trackPrefix   = regexp.MustCompile(`^([0-9]{1,3})(\s*[._–—-]\s*|\s+)(.+)$`)
	names         = regexp.MustCompile(`\s+[-–—]\s+`)
	labelCode     = regexp.MustCompile(`\([^()\[\]]*\[([^\[\]]+)\]\s*\)`)
	brackets      = regexp.MustCompile(`\[[^\[\]]+\]|\([^()]+\)`)
	yearToken     = regexp.MustCompile(`^(?:19|20)[0-9]{2}$`)
	codeToken     = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._ -]*$`)
	digit         = regexp.MustCompile(`[0-9]`)
	letter        = regexp.MustCompile(`[A-Za-z]`)
)

func splitCredit(text string) (string, string) {
	parts := names.Split(strings.TrimSpace(text), 2)
	if len(parts) == 2 {
		return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
	}
	return "", strings.TrimSpace(text)
}

func isCatalogCode(value string, square bool) bool {
	return codeToken.MatchString(value) && !yearToken.MatchString(value) &&
		((digit.MatchString(value) && letter.MatchString(value)) ||
			(square && !strings.Contains(value, " ") && strings.ToUpper(value) == value))
}

// Prefer a bracketed year over numbers embedded in an album title.
func parseRelease(folder string) (artist, album, year, code string) {
	folder = labelCode.ReplaceAllStringFunc(folder, func(token string) string {
		value := strings.TrimSpace(labelCode.FindStringSubmatch(token)[1])
		if code == "" && isCatalogCode(value, true) {
			code = value
			return " "
		}
		return token
	})
	text := brackets.ReplaceAllStringFunc(folder, func(token string) string {
		value := strings.TrimSpace(token[1 : len(token)-1])
		if year == "" && yearToken.MatchString(value) {
			year = value
			return " "
		}
		if code == "" && isCatalogCode(value, token[0] == '[') {
			code = value
			return " "
		}
		return token
	})
	words := strings.Fields(text)
	if year == "" {
		for i := len(words) - 1; i >= 0; i-- {
			if yearToken.MatchString(words[i]) {
				year = words[i]
				words = append(words[:i], words[i+1:]...)
				break
			}
		}
	}
	text = strings.Trim(strings.Join(words, " "), " -–—")
	artist, album = splitCredit(text)
	album = strings.TrimLeft(album, " -–—")
	return
}

// A disc folder names a part of the release, not its artist.
func releaseCredit(folder, parent, credit string) (artist, mixer string) {
	disc := discFolder.MatchString(strings.TrimSpace(folder))
	folders := []string{folder}
	if disc || credit == "" {
		folders = append(folders, parent)
	}
	for _, name := range folders {
		if m := mixedBy.FindStringSubmatch(name); m != nil {
			if mixer = strings.TrimSpace(m[1]); mixer != "" {
				return "", mixer
			}
		}
	}
	if disc || credit == "" {
		artist, _, year, code := parseRelease(parent)
		if artist == "" && !disc && year == "" && code == "" {
			artist = parent
		}
		if various.MatchString(parent) {
			artist = parent
		}
		credit = artist
	}
	if various.MatchString(credit) {
		credit = "Various Artists"
	}
	return credit, ""
}

// CleanTitle removes repeated leading artist credits, preserving remix credits.
func CleanTitle(artist, title string) string {
	artist = strings.TrimSpace(artist)
	for artist != "" {
		credit, rest := splitCredit(title)
		if !strings.EqualFold(credit, artist) || rest == "" {
			break
		}
		title = rest
	}
	return title
}

// Extract only an unambiguous standalone Camelot code. Avoid mistaking
// fragments of artist names, catalog codes or BPM values for keys.
func filenameKey(stem string) (string, string) {
	start, end := 0, 0
	for _, pos := range filenameToken.FindAllStringIndex(stem, -1) {
		if !camelotKey.MatchString(stem[pos[0]:pos[1]]) {
			continue
		}
		if end != 0 {
			return stem, ""
		}
		start, end = pos[0], pos[1]
	}
	if end == 0 {
		return stem, ""
	}
	key := strings.ToUpper(strings.TrimPrefix(stem[start:end], "0"))
	left, right := strings.TrimSpace(stem[:start]), strings.TrimSpace(stem[end:])
	for _, pair := range []string{"[]", "()", "{}"} {
		if strings.HasSuffix(left, pair[:1]) && strings.HasPrefix(right, pair[1:]) {
			left = strings.TrimSpace(left[:len(left)-1])
			right = strings.TrimSpace(right[1:])
			break
		}
	}
	const separators = " ._-–—"
	if left == "" {
		return strings.TrimLeft(right, separators), key
	}
	if right == "" {
		return strings.TrimRight(left, separators), key
	}
	if strings.TrimRight(left, separators) != left {
		right = strings.TrimLeft(right, separators)
	}
	return strings.TrimSpace(left + " " + right), key
}

// Suggest proposes missing fields and corrections to duplicated artist credits.
func Suggest(tags Tags, filename, folder, parent string) map[string]Suggestion {
	suggestions := map[string]Suggestion{}
	add := func(key, existing, value, source string) {
		if strings.TrimSpace(existing) == "" && value != "" {
			suggestions[key] = Suggestion{Value: value, Source: source}
		}
	}
	stem := strings.TrimSpace(strings.TrimSuffix(filename, filepath.Ext(filename)))
	ext := strings.ToLower(filepath.Ext(filename))
	prefix := filenamePrefix.FindStringSubmatch(stem)
	if prefix != nil {
		stem = strings.TrimSpace(stem[len(prefix[0]):])
	}
	if ext == ".mp3" || ext == ".flac" || ext == ".wav" {
		var key string
		if prefix != nil {
			key = camelotCode(prefix[1] + prefix[2])
		} else {
			stem, key = filenameKey(stem)
		}
		add("InitialKey", tags.InitialKey, key, "Fájlnév")
	}
	match := trackPrefix.FindStringSubmatch(stem)
	// A bare number followed by a space can be part of an artist name (50 Cent).
	numbered := match != nil && (strings.HasPrefix(match[1], "0") || strings.TrimSpace(match[2]) != "")
	if numbered {
		if n, _ := strconv.Atoi(match[1]); n > 0 {
			if tags.TrackNumber <= 0 && !tags.keepTrack {
				add("TrackNumber", "", strconv.Itoa(n), "Fájlnév")
			}
			stem = strings.TrimSpace(match[3])
		}
	}
	artist, title := splitCredit(stem)
	// Album downloads often repeat the artist before the album and track.
	if parts := names.Split(stem, 4); len(parts) == 4 && strings.EqualFold(parts[0], parts[1]) {
		if track := releaseTrack.FindStringSubmatch(parts[3]); track != nil {
			if n, _ := strconv.Atoi(track[1]); n > 0 {
				title = track[2]
				add("Album", tags.Album, parts[2], "Fájlnév")
				if tags.TrackNumber <= 0 && !tags.keepTrack {
					add("TrackNumber", "", strconv.Itoa(n), "Fájlnév")
				}
				if tags.Title == stem {
					suggestions["Title"] = Suggestion{Value: title, Source: "Fájlnév", original: stem}
				}
			}
		}
	}
	albumArtist, album, year, code := parseRelease(folder)
	if albumArtist == "" && parent == "" && year == "" && code == "" {
		// A bare collection root is not evidence of an album title.
		album = ""
	}
	albumArtist, mixer := releaseCredit(folder, parent, albumArtist)
	if artist != "" {
		add("Artist", tags.Artist, artist, "Fájlnév")
	} else if albumArtist != "Various Artists" {
		add("Artist", tags.Artist, albumArtist, "Mappa")
	}
	trackArtist := strings.TrimSpace(tags.Artist)
	if trackArtist == "" {
		trackArtist = suggestions["Artist"].Value
	}
	if cleaned := CleanTitle(trackArtist, tags.Title); cleaned != tags.Title && suggestions["Title"].Value == "" {
		suggestions["Title"] = Suggestion{Value: cleaned, Source: "Előadó eltávolítása a címből", original: tags.Title}
	} else if artist != "" || tags.Artist != "" || albumArtist != "" || numbered {
		add("Title", tags.Title, CleanTitle(trackArtist, title), "Fájlnév")
	}

	if mixer != "" {
		add("AlbumArtist", tags.AlbumArtist, mixer, "Mappa · Mixed by")
	} else if albumArtist != "" {
		add("AlbumArtist", tags.AlbumArtist, albumArtist, "Mappa")
	} else {
		add("AlbumArtist", tags.AlbumArtist, trackArtist, "Előadó")
	}
	if !strings.EqualFold(album, "Unknown Album") && suggestions["Album"].Value == "" {
		add("Album", tags.Album, album, "Mappa")
	}
	add("CatalogNumber", tags.CatalogNumber, code, "Mappa")
	if !tags.keepYear && (len(tags.Year) != 4 || strings.Trim(tags.Year, "0123456789") != "" || tags.Year == "0000") {
		add("Year", "", year, "Mappa")
	}
	return suggestions
}
