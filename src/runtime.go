package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Amazon's prettyversion first line normally reads "Kindle 5.x.y (...)". An
// unrecognised format is not proof of an old release. Never log the raw line.
func belowPluginMinimum(version string) bool {
	fields := strings.Fields(version)
	if len(fields) < 2 || fields[0] != "Kindle" {
		return false
	}
	parts := strings.Split(fields[1], ".")
	if len(parts) < 2 {
		return false
	}
	var v [3]int
	for i := 0; i < min(3, len(parts)); i++ {
		n, err := strconv.Atoi(parts[i])
		if err != nil || n < 0 {
			return false
		}
		v[i] = n
	}
	return v[0] < 5 || v[0] == 5 && (v[1] < 16 || v[1] == 16 && v[2] < 3)
}

// Old Paperwhites and Voyage can have the same screen as a recent Kindle.
// Reject known-incompatible firmware before looking at the user's library.
func checkRuntime(version, dir string) error {
	if belowPluginMinimum(version) {
		return fmt.Errorf("unsupported firmware: Custom Screensaver requires 5.16.3 or newer and kindlehf")
	}
	for _, name := range []string{"bin/screensaver_draw", "toggle.sh", "custom_ss_daemon.sh"} {
		st, err := os.Stat(filepath.Join(dir, name))
		if err != nil || !st.Mode().IsRegular() || st.Size() == 0 {
			return fmt.Errorf("Custom Screensaver missing or incomplete: %s", name)
		}
	}
	return nil
}
