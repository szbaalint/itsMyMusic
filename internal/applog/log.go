// Package applog keeps application diagnostics beside the executable.
package applog

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"
)

var (
	Info  = log.New(io.Discard, "INFO ", log.LstdFlags|log.Lmicroseconds)
	Error = log.New(io.Discard, "ERROR ", log.LstdFlags|log.Lmicroseconds)
)

func Start() func() {
	exe, err := os.Executable()
	if err == nil {
		var closeLogs func()
		closeLogs, err = open(filepath.Join(filepath.Dir(exe), "logs"))
		if err == nil {
			return closeLogs
		}
	}
	fmt.Fprintln(os.Stderr, "Naplózás:", err)
	return func() {}
}

func open(dir string) (func(), error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	file := func(name string) (*os.File, error) {
		return os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	}
	info, err := file("info.log")
	if err != nil {
		return nil, err
	}
	failures, err := file("error.log")
	if err != nil {
		info.Close()
		return nil, err
	}
	Info.SetOutput(info)
	Error.SetOutput(failures)
	Info.Printf("Indítás: %q", os.Args[0])
	return func() {
		Info.Print("Kilépés")
		Info.SetOutput(io.Discard)
		Error.SetOutput(io.Discard)
		info.Close()
		failures.Close()
	}, nil
}

// Operation records a start immediately, so blocked calls are visible too.
func Operation(name string) func(*error) {
	start := time.Now()
	Info.Printf("%s: indul", name)
	return func(err *error) {
		if *err != nil {
			Error.Printf("%s (%s): %v", name, time.Since(start), *err)
			return
		}
		Info.Printf("%s: kész (%s)", name, time.Since(start))
	}
}
