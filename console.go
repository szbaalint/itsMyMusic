//go:build !gui

package main

import (
	"fmt"
	"os"

	"itsMyMusic/internal/applog"
	"itsMyMusic/internal/organizer"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Println(appVersion)
		return
	}
	defer applog.Start()()
	path := ""
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	organizer.Run(os.Stdin, os.Stdout, path)
}
