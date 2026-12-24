// Package language selects text shown outside the web interface.
package language

import "sync/atomic"

var hungarian atomic.Bool

func Set(code string) { hungarian.Store(code == "hu") }

func Text(en, hu string) string {
	if hungarian.Load() {
		return hu
	}
	return en
}
