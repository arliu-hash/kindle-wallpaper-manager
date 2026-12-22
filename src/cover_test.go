package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"os"
	"strings"
	"testing"
)

func TestLauncher(t *testing.T) {
	if os.Getenv("LAUNCHER") != "1" {
		t.Skip("set LAUNCHER=1 to regenerate the cover")
	}
	logo := newSheet()
	logo.box(0, 0, 360, 480, 6, black)
	logo.fill(0, 0, 360, 105, black)
	logo.center(180, 52, 60, white, "壁纸管理")
	// Use a generic gallery symbol, independent of any wallpaper library.
	logo.box(49, 172, 262, 224, 9, black)
	logo.circle(236, 231, 24, black)
	logo.line(55, 346, 132, 248, 6, black)
	logo.line(132, 248, 239, 389, 6, black)
	logo.line(207, 347, 256, 294, 6, black)
	logo.line(256, 294, 304, 355, 6, black)
	must(t, os.MkdirAll("../Kindle/documents", 0755))
	var buf bytes.Buffer
	must(t, png.Encode(&buf, logo.SubImage(image.Rect(0, 0, 360, 480))))
	src, e := os.ReadFile("../launcher.sh")
	must(t, e)
	code := strings.Replace(string(src), "ICON_DATA", "data:image/png;base64,"+base64.StdEncoding.EncodeToString(buf.Bytes()), 1)
	must(t, os.WriteFile("../Kindle/documents/Wallpaper Manager.sh", []byte(code), 0755))
	must(t, os.WriteFile("../cover.png", buf.Bytes(), 0644))
}
