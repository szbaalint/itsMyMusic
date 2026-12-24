package main

import (
	_ "embed"
	"strings"
)

//go:embed manifest.MF
var manifest string

var appVersion = strings.TrimPrefix(strings.TrimSpace(manifest), "version=")
