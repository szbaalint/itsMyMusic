//go:build !gui

package main

import (
	"os"

	"itsMyMusic/internal/applog"
	"itsMyMusic/internal/organizer"
)

func main() {
	defer applog.Start()()
	path := ""
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	organizer.Run(os.Stdin, os.Stdout, path)
}
