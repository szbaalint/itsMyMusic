package organizer

import (
	"fmt"
	"os"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

func init() {
	consoleView = windowsView
	cloudPlaceholder = func(info os.FileInfo) bool {
		// Use attributes already returned by directory enumeration, without opening the file.
		const offline = 0x1000
		const recallOnOpen = 0x40000
		const pinned = 0x80000
		const unpinned = 0x100000
		const recallOnDataAccess = 0x400000
		data, ok := info.Sys().(*syscall.Win32FileAttributeData)
		return ok && data.FileAttributes&syscall.FILE_ATTRIBUTE_DIRECTORY == 0 && data.FileAttributes&(offline|recallOnOpen|pinned|unpinned|recallOnDataAccess) != 0
	}
}

var kernel = syscall.NewLazyDLL("kernel32.dll")
var getDrives = kernel.NewProc("GetLogicalDrives")
var setMode = kernel.NewProc("SetConsoleMode")
var getKey = kernel.NewProc("ReadConsoleInputW")

func driveList() ([]string, error) {
	mask, _, err := getDrives.Call()
	if mask == 0 {
		return nil, err
	}
	var drives []string
	for i := 0; i < 26; i++ {
		if mask&(1<<i) != 0 {
			drives = append(drives, fmt.Sprintf("%c:\\", 'A'+i))
		}
	}
	return drives, nil
}

func readKey() string { return consoleKey(false) }

func consoleKey(edit bool) string {
	var high rune
	for {
		// INPUT_RECORD with a KEY_EVENT_RECORD payload. Read Shift from the
		// event itself so Caps Lock cannot start a folder-wide download.
		var event struct {
			kind, padding          uint16
			down                   int32
			repeat, vk, scan, char uint16
			modifiers              uint32
		}
		var count uint32
		ok, _, _ := getKey.Call(uintptr(syscall.Stdin), uintptr(unsafe.Pointer(&event)), 1, uintptr(unsafe.Pointer(&count)))
		if ok == 0 {
			return "exit"
		}
		if event.kind != 1 || event.down == 0 {
			continue
		}
		if edit {
			switch event.char {
			case 27:
				return "escape"
			case 13:
				return "open"
			case 8:
				return "back"
			case 3:
				return "exit"
			}
			ch := rune(event.char)
			if ch < 32 {
				continue
			}
			if ch >= 0xd800 && ch <= 0xdbff {
				high = ch
				continue
			}
			if high != 0 {
				ch = utf16.DecodeRune(high, ch)
			}
			return string(ch)
		}
		switch event.vk {
		case 0x21:
			return "pageUp"
		case 0x22:
			return "pageDown"
		case 0x26:
			return "up"
		case 0x28:
			return "down"
		case 0x25:
			return "back"
		case 0x27:
			return "open"
		}
		switch event.char {
		case 13:
			return "open"
		case 8:
			return "back"
		case 9:
			return "tab"
		case 's', 'S':
			return "search"
		case 'i', 'I':
			const shiftPressed = 0x10
			if event.modifiers&shiftPressed != 0 {
				return "loadFolderTags"
			}
			return "loadTags"
		case 'm', 'M':
			return "music"
		case 'f', 'F':
			return "files"
		case 'd', 'D':
			return "drives"
		case 'y', 'Y':
			return "choose"
		case 27:
			return "escape"
		case 'q', 'Q', 3, 0xffff:
			return "exit"
		}
	}
}

func windowsView(root *node, previous string) (string, error) {
	var mode uint32
	if err := syscall.GetConsoleMode(syscall.Stdin, &mode); err != nil {
		return "", err
	}
	if err := syscall.GetConsoleMode(syscall.Stdout, &mode); err != nil {
		return "", err
	}
	if err := getKey.Find(); err != nil {
		return "", err
	}
	const virtualTerminalProcessing = 4
	handle := uintptr(syscall.Stdout)
	if ok, _, err := setMode.Call(handle, uintptr(mode|virtualTerminalProcessing)); ok == 0 {
		return "", err
	}
	defer setMode.Call(handle, uintptr(mode))
	fmt.Print("\x1b[?1049h\x1b[?25l")
	defer fmt.Print("\x1b[?25h\x1b[?1049l")
	if root != nil {
		draw := func(s string) { fmt.Print("\x1b[H\x1b[2J", s) }
		return browse(root, windowSize, draw, func() string {
			k := readKey()
			if k != "search" {
				return k
			}
			width, _ := windowSize()
			return searchPrompt(width, draw, func() string { return consoleKey(true) })
		}), nil
	}
	if previous != "" {
		fmt.Print("\x1b[H\x1b[2JLegutóbbi zenemappa\n", previous, "\n\nEnter Megnyitás    Esc Másik mappa")
		switch previousChoice(readKey) {
		case "open":
			return previous, nil
		case "exit":
			return "", nil
		}
	}
	return pick(windowSize, driveList, func(s string) { fmt.Print("\x1b[H\x1b[2J", s) }, readKey)
}

var getBufferInfo = kernel.NewProc("GetConsoleScreenBufferInfo")

func windowSize() (int, int) {
	// Win32 CONSOLE_SCREEN_BUFFER_INFO
	var info struct {
		Size, Cursor             [2]int16
		Attributes               uint16
		Left, Top, Right, Bottom int16
		Maximum                  [2]int16
	}
	ok, _, _ := getBufferInfo.Call(uintptr(syscall.Stdout), uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return 80, 20
	}
	return int(info.Right-info.Left) + 1, int(info.Bottom-info.Top) + 1
}
