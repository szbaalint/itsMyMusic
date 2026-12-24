package organizer

import "strings"

const headerRows = 4

func pageRows(height int) int { return max(1, height-headerRows) }

func move(index, count, rows int, key string) int {
	switch key {
	case "up":
		index--
	case "down":
		index++
	case "pageUp":
		index -= rows
	case "pageDown":
		index += rows
	}
	return max(0, min(index, count-1))
}

func clip(line string, width int) string {
	r := []rune(line)
	limit := max(1, width-1)
	if len(r) > limit {
		return string(r[:limit-1]) + "…"
	}
	return line
}

func listScreen(width, height, index, count int, header []string, empty string, row func(int) (string, string)) string {
	rows := max(1, height-len(header))
	start := max(0, min(index-rows/2, count-rows))
	var lines []string
	for _, line := range header {
		lines = append(lines, clip(line, width))
	}
	if count == 0 {
		lines = append(lines, clip(empty, width))
	}
	for i := start; i < min(start+rows, count); i++ {
		marker := "  "
		if i == index {
			marker = "> "
		}
		name, color := row(i)
		line := clip(marker+name, width)
		if color != "" {
			line = color + line + "\x1b[0m"
		}
		lines = append(lines, line)
	}
	return strings.Join(lines[max(0, len(lines)-max(1, height)):], "\n")
}

// Apply terminal styles after clipping so even narrow windows get a color reset.
func tabBar(width int, resultsActive bool) string {
	folders, results := "[Mappák]", " Találatok "
	if resultsActive {
		folders, results = " Mappák ", "[Találatok]"
	}
	bar := clip(folders+"  "+results+"    Tab Váltás   S Keresés", width)
	active := folders
	if resultsActive {
		active = results
	}
	return strings.Replace(bar, active, "\x1b[1;30;106m"+active+"\x1b[0m", 1) + "\n"
}
