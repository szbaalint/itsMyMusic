package organizer

import "fmt"

// Fail closed on platforms without a system Recycle Bin implementation.
var recycle = func(path string) error {
	return fmt.Errorf("Nem sikerült a Lomtárba helyezni: %s", path)
}
