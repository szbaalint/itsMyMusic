package organizer

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"itsMyMusic/internal/applog"
	"strconv"
	"strings"
)

func (n *node) details() string {
	if n.err != nil {
		return " [Hiba: " + n.err.Error() + "]"
	}
	if n.directory() {
		return fmt.Sprintf(" [mappa, %d elem]", len(n.children))
	}
	if !n.file() {
		return " [hivatkozás vagy speciális fájl, kihagyva]"
	}
	return fmt.Sprintf("  %d bájt  |  %s", n.info.Size(), n.info.ModTime().Local().Format("2006-01-02 15:04:05"))
}

func (n *node) printTree(out io.Writer, prefix string, deep bool) {
	for i, c := range n.children {
		branch, indent := "├── ", "│   "
		if i == len(n.children)-1 {
			branch, indent = "└── ", "    "
		}
		number := ""
		if prefix == "" {
			number = fmt.Sprintf("%d. ", i+1)
		}
		fmt.Fprintln(out, prefix+branch+number+c.name+c.details())
		if deep {
			c.printTree(out, prefix+indent, true)
		}
	}
}

const help = "Szám: mappa megnyitása vagy fájladatok | ..: fel | /: gyökér\nfa: teljes részfa | lista: aktuális mappa | új: másik mappa | q: kilépés"

var consoleView func(*node, string) (string, error)

func Run(in io.Reader, out io.Writer, path string) {
	input := bufio.NewScanner(in)
	fmt.Fprintln(out, "itsMyMusic")
	interactive := consoleView != nil && in == os.Stdin && out == os.Stdout
	previous := ""
	if interactive && path == "" {
		previous = LastFolder()
	}
	var stack []*node
	for {
		if path != "" {
			fmt.Fprintln(out, "Beolvasás…")
			applog.Info.Printf("Beolvasás: %q", path)
			root, err := load(path)
			path = ""
			if err != nil {
				applog.Error.Print(err)
				fmt.Fprintln(out, "Hiba:", err)
			} else {
				if interactive {
					if saveErr := SaveFolder(root.name); saveErr != nil {
						applog.Error.Print(saveErr)
						fmt.Fprintln(out, "Mentési hiba:", saveErr)
					}
					action, viewErr := consoleView(root, "")
					if viewErr == nil {
						if action == "drives" {
							continue
						}
						return
					}
					applog.Error.Print(viewErr)
					fmt.Fprintln(out, "A konzolos böngésző nem érhető el:", viewErr)
				}
				stack = []*node{root}
			}
		}
		if len(stack) == 0 {
			if interactive {
				selected, err := consoleView(nil, previous)
				previous = ""
				if err == nil {
					if selected == "" {
						return
					}
					path = selected
					continue
				}
				applog.Error.Print(err)
				fmt.Fprintln(out, "A konzolos választó nem érhető el:", err)
			}
			fmt.Fprint(out, `Gyökérmappa útvonala (pl. D:\Zene, q: kilépés) > `)
			if !input.Scan() {
				return
			}
			path = strings.Trim(strings.TrimSpace(input.Text()), `"`)
			if path == "q" {
				return
			}
			continue
		}
		current := stack[len(stack)-1]
		folder := stack[0].name
		for _, part := range stack[1:] {
			folder = filepath.Join(folder, part.name)
		}
		fmt.Fprintln(out, "\n"+folder+current.details())
		current.printTree(out, "", false)
		fmt.Fprintln(out, help)
	prompt:
		for {
			fmt.Fprint(out, "> ")
			if !input.Scan() {
				return
			}
			cmd := strings.ToLower(strings.TrimSpace(input.Text()))
			switch cmd {
			case "q":
				return
			case "új", "uj":
				stack = nil
			case "/":
				stack = stack[:1]
			case "..":
				if len(stack) > 1 {
					stack = stack[:len(stack)-1]
				}
			case "lista":
			case "fa":
				fmt.Fprintln(out, folder)
				current.printTree(out, "", true)
				fmt.Fprintln(out, help)
				continue
			default:
				i, err := strconv.Atoi(cmd)
				if err != nil || i < 1 || i > len(current.children) {
					fmt.Fprintln(out, "Érvénytelen választás.")
					continue
				}
				child := current.children[i-1]
				if !child.directory() || child.err != nil {
					fmt.Fprintln(out, filepath.Join(folder, child.name)+child.details())
					continue
				}
				stack = append(stack, child)
			}
			break prompt
		}
	}
}
