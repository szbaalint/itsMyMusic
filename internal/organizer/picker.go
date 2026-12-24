package organizer

import (
	"fmt"
	"os"
	"path/filepath"
)

type location struct {
	path  string
	names []string
	index int
}

func (l *location) display(width, height int, message string) string {
	title := l.path
	if title == "" {
		title = "Meghajtók"
	}
	status := fmt.Sprintf("%d / %d", min(l.index+1, len(l.names)), len(l.names))
	if message != "" {
		status = message
	}
	help := "D Meghajtók   Esc Kilépés"
	if l.path != "" {
		help += "   Y Ezt a mappát választom"
	}
	header := [headerRows]string{title, status, "↑ ↓ Mozgás   PgUp/PgDn Lapozás   Enter Megnyitás   ← Vissza", help}
	return listScreen(width, height, l.index, len(l.names), header[:], "(Nincs megnyitható elem)", func(i int) (string, string) { return l.names[i], "" })
}

func pick(size func() (int, int), drives func() ([]string, error), draw func(string), key func() string) (string, error) {
	names, err := drives()
	if err != nil {
		return "", err
	}
	stack := []location{{names: names}}
	message := ""
	for {
		l := &stack[len(stack)-1]
		width, height := size()
		draw(l.display(width, height, message))
		message = ""
		switch k := key(); k {
		case "exit", "escape":
			return "", nil
		case "choose":
			if l.path != "" {
				return l.path, nil
			}
			message = "Előbb nyiss meg egy meghajtót."
		case "up", "down", "pageUp", "pageDown":
			l.index = move(l.index, len(l.names), pageRows(height), k)
		case "back":
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
		case "drives":
			names, err := drives()
			if err != nil {
				message = err.Error()
				continue
			}
			stack = []location{{names: names}}
		case "open":
			if len(l.names) == 0 {
				continue
			}
			path := filepath.Join(l.path, l.names[l.index])
			entries, err := os.ReadDir(path)
			if err != nil {
				message = "Nem nyitható meg: " + err.Error()
				continue
			}
			next := location{path: path}
			for _, entry := range entries {
				if entry.IsDir() {
					next.names = append(next.names, entry.Name())
				}
			}
			stack = append(stack, next)
		}
	}
}
