package main

import (
	"errors"
	"os"
)

// The Windows host builds the launcher and the ARM executable. It does not
// run the Linux reader or implement the Kindle's device lock.
func lockGallery(*os.File) error {
	return errors.New("run the gallery on Kindle, not on the build host")
}
