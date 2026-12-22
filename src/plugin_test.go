package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Run only the original plugin's list and draw functions. Redirect every path
// into a fixture and replace the renderer with a filename recorder.
func TestExistingDaemon(t *testing.T) {
	path := os.Getenv("PW6_TEST_DAEMON")
	if path == "" {
		t.Skip("set PW6_TEST_DAEMON to a trusted copy of custom_ss_daemon.sh")
	}
	data, e := os.ReadFile(path)
	must(t, e)
	text := string(data)
	a := strings.Index(text, "list_screensaver_images()")
	b := strings.Index(text, "# ----- startup validation")
	if a < 0 || b < a {
		t.Fatal("plugin has changed")
	}
	l := fixture(t)
	// Legacy installations use the original filenames.
	ok := func() error { return nil }
	must(t, l.apply("shuffle", ok, ok))
	if len(l.rotation()) != 3 {
		t.Fatal("legacy list not detected")
	}
	order := []string{"测试一 张.PNG", "另一个.png", original}
	dir := t.TempDir()
	draw := filepath.Join(dir, "record")
	must(t, os.WriteFile(draw, []byte("#!/bin/sh\nbasename \"$1\" >> \"$OUTPUT\"\n"), 0755))
	script := text[a:b] + `
log(){ :; }
SS_DIR="$1"
DRAW="$2/record"
OUTPUT="$2/played"
export OUTPUT
INDEXFILE="$2/last"
MODEFILE="$2/mode"
LOG="$2/log"
echo -1 > "$INDEXFILE"
echo "$3" > "$MODEFILE"
: > "$OUTPUT"
for i in 1 2 3 4 5 6; do draw_screensaver || exit 1; done
cat "$OUTPUT"
`
	for _, mode := range []string{"sequence", "shuffle"} {
		must(t, l.play(order, mode, func(m string) error { return nil }))
		which := "sequential"
		if mode == "shuffle" {
			which = "shuffle"
		}
		buf, e := exec.Command("sh", "-c", script, "test", l.active, dir, which).CombinedOutput()
		if e != nil {
			t.Fatal(e, string(buf))
		}
		list := strings.Fields(string(buf))
		if len(list) != 6 {
			t.Fatal(list)
		}
		names, e := images(l.active, true)
		must(t, e)
		for i, file := range list {
			if !slices.Contains(names, file) || i > 0 && file == list[i-1] {
				t.Fatal(mode, list)
			}
			if mode == "sequence" && !sameFile(filepath.Join(l.active, file), filepath.Join(l.shelf, order[i%3])) {
				t.Fatal("out of order", list)
			}
		}
		t.Log(mode, list)
	}
}
