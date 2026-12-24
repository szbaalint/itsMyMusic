package organizer

import (
	"fmt"
	"path/filepath"
	"strings"

	"itsMyMusic/internal/metadata"
)

func fileSize(bytes int64) string {
	unit, divisor := "KB", 1024.0
	if bytes >= 1024*1024 {
		unit, divisor = "MB", 1024*1024
	}
	return strings.Replace(fmt.Sprintf("%.2f %s", float64(bytes)/divisor, unit), ".", ",", 1)
}

type columns struct {
	kind, name, size, date, ext int
	text, year                  int
	musicOnly                   bool
}

func tableColumns(width int) columns {
	c := columns{kind: 1, size: 14, date: 19, ext: 12}
	if width < 75 {
		c = columns{kind: 1, size: 12, date: 16, ext: 6}
	}
	// Reserve the selection marker, four spaces between columns and the last console cell.
	c.name = max(1, width-7-c.kind-c.size-c.date-c.ext)
	return c
}

func (c columns) format(kind, name, size, date, ext string) string {
	return fmt.Sprintf("%-*s %-*s %*s %-*s %s", c.kind, kind, c.name, clip(name, c.name+1), c.size, clip(size, c.size+1), c.date, date, clip(ext, c.ext+1))
}

func browserColumns(width int, music bool) columns {
	return fitColumns(width, music, width >= 130)
}

func fitColumns(width int, music, wide bool) columns {
	c := tableColumns(width)
	if wide && music {
		c.year = 12
		c.text = min(32, (c.name-15-6-c.year-5)/3)
		c.name -= 3*c.text + 6 + c.year + 5
	} else if music {
		c.musicOnly = true
		c.year = 12
		if width < 75 {
			c.year = 4
		}
		available := width - 3 - c.kind - 6 - c.year - 6
		c.text = max(1, available/4)
		c.name = max(1, available-3*c.text)
	}
	return c
}

func (c columns) line(kind, name, size, date, ext string, m metadata.Tags) string {
	base := c.format(kind, name, size, date, ext)
	if c.text == 0 {
		return base
	}
	if c.musicOnly {
		base = fmt.Sprintf("%-*s %-*s", c.kind, kind, c.name, clip(name, c.name+1))
	} else {
		base += strings.Repeat(" ", c.ext-len([]rune(clip(ext, c.ext+1))))
	}
	return base + fmt.Sprintf(" %-*s %-*s %-*s %6s %s", c.text, clip(m.Artist, c.text+1), c.text, clip(m.Title, c.text+1), c.text, clip(m.Album, c.text+1), clip(m.Length, 7), clip(m.Year, c.year+1))
}

func (c columns) header() string {
	year := "Release year"
	if c.year == 4 {
		year = "Year"
	}
	m := metadata.Tags{Artist: "Artist", Title: "Title", Album: "Album", Length: "Length", Year: year}

	if c.ext == 6 {
		return "  " + c.line("T", "Név", "Méret", "Módosítás ideje", "Kit.", m)
	}
	return "  " + c.line("T", "Név", "Méret", "Módosítás ideje", "Kiterjesztés", m)
}

func (c columns) row(n *node) (string, string) {
	kind, name, size, date, ext, color := "", n.name, "", "", "", "\x1b[37m"
	if n.info != nil {
		date = n.info.ModTime().Local().Format("2006-01-02 15:04:05")[:c.date]
	}
	if n.directory() {
		kind, color = "D", "\x1b[96m"
	} else if n.file() {
		size = fileSize(n.info.Size())
		suffix := filepath.Ext(name)
		if suffix != name {
			ext = strings.TrimPrefix(suffix, ".")
		}
	} else if n.err == nil {
		name = "[Kihagyva] " + name
	}
	if n.err != nil {
		name = "[Hiba] " + name
	}
	return c.line(kind, name, size, date, ext, n.music), color
}
