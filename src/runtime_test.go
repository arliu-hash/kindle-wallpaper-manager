package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRuntimeGate(t *testing.T) {
	d := t.TempDir()
	for _, v := range []string{"5.6.1.1", "5.12.2.2", "5.13.6", "5.16.2.1.1", "5.16.2", "5.16"} {
		err := checkRuntime("Kindle "+v+" (build)", d)
		if err == nil || !strings.Contains(err.Error(), "unsupported firmware") {
			t.Errorf("missed legacy firmware %s: %v", v, err)
		}
	}
	for _, name := range []string{"bin/screensaver_draw", "toggle.sh", "custom_ss_daemon.sh"} {
		path := filepath.Join(d, name)
		must(t, os.MkdirAll(filepath.Dir(path), 0700))
		must(t, os.WriteFile(path, nil, 0600))
		if checkRuntime("Kindle 5.18.1.1.1", d) == nil {
			t.Fatal("empty dependency accepted", name)
		}
		must(t, os.WriteFile(path, []byte("mock"), 0600))
	}
	for _, v := range []string{"Kindle 5.16.3", "Kindle 5.18.1.1.1 (build)", "Kindle 5.18.2.1.1", "Kindle 5.19.2", "Kindle 5.20.3", "", "unknown"} {
		must(t, checkRuntime(v, d))
	}
}

func TestColorWallpaperCopies(t *testing.T) {
	l := fixture(t)
	name := "color.png"
	file := filepath.Join(l.shelf, name)
	f, e := os.Create(file)
	must(t, e)
	pic := image.NewNRGBA(image.Rect(0, 0, 12, 16))
	pic.SetNRGBA(5, 5, color.NRGBA{20, 200, 140, 155})
	must(t, png.Encode(f, pic))
	must(t, f.Close())
	must(t, l.refresh())
	ok := func() error { return nil }
	must(t, l.apply(name, ok, ok))
	if !identical(file, filepath.Join(l.active, name)) {
		t.Fatal("color file changed on apply")
	}
	must(t, l.play([]string{name, original}, "sequence", func(string) error { return nil }))
	files, err := images(l.active, true)
	must(t, err)
	if len(files) != 2 || !identical(file, filepath.Join(l.active, files[0])) {
		t.Fatal("color file changed in rotation")
	}
}
