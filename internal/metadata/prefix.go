package metadata

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	numericKey     = regexp.MustCompile(`(?i)^0?([1-9]|1[0-2])\s*([abmd])$`)
	noteKey        = regexp.MustCompile(`(?i)^([a-g])\s*([#♯b♭]?)\s*(m|min|minor|maj|major)?$`)
	tempoTag       = regexp.MustCompile(`(?i)^([0-9]+)(?:[.,]([0-9]+))?\s*(?:bpm)?$`)
	filenamePrefix = regexp.MustCompile(`(?i)^\[(0?[1-9]|1[0-2])([ab])\]\s*\[[0-9]+(?:[.,][0-9]+)?\s*bpm\]\s*`)
)

// Use the same wheel as the catalog's Camelot column.
func camelotCode(key string) string {
	key = strings.TrimSpace(key)
	if m := numericKey.FindStringSubmatch(key); m != nil {
		n, _ := strconv.Atoi(m[1])
		switch strings.ToUpper(m[2]) {
		case "M":
			return strconv.Itoa((n+6)%12+1) + "A"
		case "D":
			return strconv.Itoa((n+6)%12+1) + "B"
		default:
			return m[1] + strings.ToUpper(m[2])
		}
	}
	m := noteKey.FindStringSubmatch(key)
	if m == nil {
		return ""
	}
	note := strings.ToUpper(m[1]) + strings.NewReplacer("♯", "#", "♭", "b").Replace(strings.ToLower(m[2]))
	wheel := []string{"B Cb", "F# Gb", "Db C#", "Ab G#", "Eb D#", "Bb A#", "F", "C", "G", "D", "A", "E"}
	letter := "B"
	if m[3] == "m" || strings.HasPrefix(strings.ToLower(m[3]), "min") {
		wheel = []string{"Ab G#", "Eb D#", "Bb A#", "F", "C", "G", "D", "A", "E", "B", "F# Gb", "C# Db"}
		letter = "A"
	}
	for i, notes := range wheel {
		for _, alias := range strings.Fields(notes) {
			if alias == note {
				return strconv.Itoa(i+1) + letter
			}
		}
	}
	return ""
}

func (t Tags) FilenamePrefix() string {
	key := camelotCode(t.InitialKey)
	bpm := tempoTag.FindStringSubmatch(strings.TrimSpace(t.BPM))
	if key == "" || bpm == nil {
		return ""
	}
	whole := strings.TrimLeft(bpm[1], "0")
	if whole == "" {
		return ""
	}
	if decimal := strings.TrimRight(bpm[2], "0"); decimal != "" {
		whole += "." + decimal
	}
	return "[" + key + "] [" + whole + "BPM] "
}
