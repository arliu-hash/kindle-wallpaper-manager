package main

import (
	"context"
	"errors"
	"github.com/jezek/xgb"
	x "github.com/jezek/xgb/xproto"
	"image"
	"image/color"
	"image/png"
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func fixture(t *testing.T) *library {
	d := t.TempDir()
	for _, dir := range []string{"Wallpapers-PW6", "screensavers"} {
		must(t, os.Mkdir(filepath.Join(d, dir), 0700))
	}
	for i, n := range []string{original, "测试一 张.PNG", "另一个.png"} {
		f, e := os.Create(filepath.Join(d, "Wallpapers-PW6", n))
		must(t, e)
		pic := image.NewNRGBA(image.Rect(0, 0, 16, 24))
		pic.Set(1, 1, color.NRGBA{0, 0, 0, byte(77 + i)})
		must(t, png.Encode(f, pic))
		must(t, f.Close())
	}
	must(t, os.WriteFile(filepath.Join(d, "Wallpapers-PW6", "broken.png"), []byte("bad"), 0644))
	must(t, os.WriteFile(filepath.Join(d, "screensavers", "README.txt"), []byte("notes"), 0644))
	must(t, copyNew(filepath.Join(d, "Wallpapers-PW6", original), filepath.Join(d, "screensavers", original)))
	l, e := openLibrary(d)
	must(t, e)
	return l
}
func TestRollback(t *testing.T) {
	lib := fixture(t)
	ok := func() error { return nil }
	fail := func() error { return errors.New("offline") }
	for _, bad := range []string{"missing.png", "broken.png", "../image.png", "shuffle", "另一个.png"} {
		if lib.apply(bad, fail, fail) == nil {
			t.Fatal("unsafe selection", bad)
		}
		list, e := images(lib.active, true)
		must(t, e)
		if len(list) != 1 || list[0] != original || !identical(filepath.Join(lib.shelf, original), filepath.Join(lib.active, original)) {
			t.Fatal("rollback failed")
		}
	}
	must(t, lib.apply("shuffle", ok, ok))
	if id, _ := lib.current(true, "shuffle"); id != "shuffle" {
		t.Fatal("mode")
	}
	list, e := images(lib.active, true)
	must(t, e)
	if len(list) != 3 {
		t.Fatal(list)
	}
	for _, name := range list {
		if !identical(filepath.Join(lib.active, name), filepath.Join(lib.shelf, name)) {
			t.Fatal(name)
		}
	}
	called := false
	must(t, lib.apply("stock", fail, func() error { called = true; return nil }))
	if !called {
		t.Fatal("stock")
	}
	must(t, lib.apply("测试一 张.PNG", ok, fail))
	must(t, os.WriteFile(filepath.Join(lib.active, "mine.jpg"), []byte("hand added"), 0644))
	must(t, lib.apply("restore", ok, fail))
	backups, _ := filepath.Glob(filepath.Join(lib.active, ".gallery-*", "previous", "mine.jpg"))
	if len(backups) != 1 || read(backups[0]) != "hand added" || read(filepath.Join(lib.active, "README.txt")) != "notes" {
		t.Fatal("lost external file")
	}
}
func TestTouch(t *testing.T) {
	b := button(20, 20, 110, 110, "confirm", 0)
	s := newSheet()
	s.target(b)
	now := time.Now()
	ch := make(chan pointer, 12)
	for _, p := range []pointer{{21, 21, true, now.Add(-time.Second)}, {21, 21, false, now}, {21, 21, true, now}, {127, 126, false, now}, {140, 144, true, now}, {34, 42, false, now}} {
		ch <- p
	}
	close(ch)
	if _, ok := awaitTap(context.Background(), ch, s, now); ok {
		t.Fatal("accepted stale tap or drag")
	}
	if u, v := testDisplay(t, H, W).point(1695-400, 300); u != 300 || v != 400 {
		t.Fatal("rotated tap")
	}
}
func TestWindow(t *testing.T) { allViews(t, checkWindow) }
func checkWindow(t *testing.T, view display, ww, hh int) {
	// Minimal in-memory X11 peer. Exercise the actual XGB setup, client window,
	// press/release delivery, target hit testing, and teardown without GUI access.
	t.Setenv("XAUTHORITY", filepath.Join(t.TempDir(), "unused"))
	left, right := net.Pipe()
	defer right.Close()
	right.SetDeadline(time.Now().Add(5 * time.Second))
	go func() {
		defer right.Close()
		raw := make([]byte, 12)
		if _, e := io.ReadFull(right, raw); e != nil {
			return
		}
		info := x.SetupInfo{Status: 1, ProtocolMajorVersion: 11, ResourceIdBase: 0x200000, ResourceIdMask: 0x1fffff, MaximumRequestLength: 65535, RootsLen: 1, Roots: []x.ScreenInfo{{Root: 1, WidthInPixels: uint16(ww), HeightInPixels: uint16(hh), RootDepth: 8}}}
		data := info.Bytes()
		xgb.Put16(data[6:], uint16((len(data)-8)/4))
		right.Write(data)
		var id x.Window
		for seq := 1; ; seq++ {
			var header [4]byte
			if _, e := io.ReadFull(right, header[:]); e != nil {
				return
			}
			body := make([]byte, 4*int(xgb.Get16(header[2:]))-4)
			if _, e := io.ReadFull(right, body); e != nil {
				return
			}
			switch header[0] {
			case 1:
				id = x.Window(xgb.Get32(body))
			case 8:
				u, v := physical(view, 924, 1328)
				ev := x.ButtonPressEvent{Event: id, Detail: 1, EventX: u, EventY: v, SameScreen: true}
				for _, v := range []byte{4, 5} {
					buf := ev.Bytes()
					buf[0] = v
					xgb.Put16(buf[2:], uint16(seq))
					right.Write(buf)
				}
			case 43:
				reply := make([]byte, 32)
				reply[0] = 1
				xgb.Put16(reply[2:], uint16(seq))
				right.Write(reply)
			}
		}
	}()
	c, e := xgb.NewConnNet(left)
	must(t, e)
	monitor, e := attach(c)
	must(t, e)
	defer monitor.close()
	ctx, end := context.WithTimeout(context.Background(), 2*time.Second)
	defer end()
	go monitor.events(ctx, end)
	s := newSheet()
	s.target(button(900, 1300, 50, 50, "view", 1))
	if target, ok := awaitTap(ctx, monitor.input, s, time.Time{}); !ok || target.action != "view" {
		t.Fatal("tap not received")
	}
}
