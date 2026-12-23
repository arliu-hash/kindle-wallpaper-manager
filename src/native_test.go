package main

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jezek/xgb"
	x "github.com/jezek/xgb/xproto"
)

func TestNativeKeys(t *testing.T) {
	f := fieldFor(newKeyboard("示例图"))
	for _, a := range []struct {
		syms     []x.Keysym
		mod      uint16
		expected string
	}{
		{[]x.Keysym{0x1000000 + '黑'}, 0, "黑"},
		{[]x.Keysym{'猫'}, 0, "黑猫"},
		{[]x.Keysym{'a', 'A'}, x.ModMaskShift, "黑猫A"},
		{[]x.Keysym{'3'}, 0, "黑猫A3"},
		{[]x.Keysym{0xff51}, 0, "黑猫A3"},
		{[]x.Keysym{0xff08}, 0, "黑猫3"},
		{[]x.Keysym{0xffff}, 0, "黑猫"},
		{[]x.Keysym{'a'}, x.ModMaskControl, "黑猫"},
	} {
		f.change(decodeKey(a.syms, a.mod))
		if string(f.k.title) != a.expected {
			t.Fatal(string(f.k.title), a.expected)
		}
	}
	f.position(333)
	f.change(editEvent{"text", "晚安"})
	if string(f.k.title) != "晚安黑猫" {
		t.Fatal(f.k.title)
	}
	f.change(editEvent{"text", "🌙"})
	if f.k.tip == "" || string(f.k.title) != "晚安黑猫" {
		t.Fatal("unsupported input")
	}
	f.change(editEvent{"text", "012345678"})
	if f.k.tip == "" || string(f.k.title) != "晚安黑猫" {
		t.Fatal("too long")
	}
	f.change(editEvent{action: "clear"})
	if len(f.k.title) != 0 || f.cursor != 0 {
		t.Fatal("clear")
	}
	if a, _ := testDisplay(t, W, H).panelHeight("0:1020:1272:676"); a != 1020 {
		t.Fatal("bounds")
	}
}
func TestKeyboardOwnership(t *testing.T) {
	ctx := context.Background()
	calls := 0
	kb := kbSession{call: func(ctx context.Context, prop, val string) (string, error) {
		calls++
		if prop != "show" {
			t.Fatalf("interfered with other keyboard %q", prop)
		}
		return "1", nil
	}}
	if kb.start(ctx) == nil {
		t.Fatal("opened over another app")
	}
	kb.close()
	if calls != 1 {
		t.Fatal(calls)
	}
	kb = kbSession{call: func(ctx context.Context, prop, val string) (string, error) {
		if prop == "show" {
			return "0", nil
		}
		if prop == "open" {
			return "", errors.New("unsupported")
		}
		t.Fatal("unexpected close after rejection")
		return "", nil
	}}
	if kb.start(ctx) == nil {
		t.Fatal("accepted failed start")
	}
	kb.close()
}
func TestNativePanel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "panel.png")
	writeTestPNG(t, path, 1)
	im, e := readImage(path)
	must(t, e)
	f := fieldFor(newKeyboard("示例图"))
	s := f.render(scale(im, 360, 480, nil))
	save(t, os.Getenv("PREVIEWS"), "native-panel", s.Gray.SubImage(image.Rect(0, 0, W, 717)))
	for i, b := range s.targets {
		if b.box.Max.Y > 700 {
			t.Fatalf("overlap keyboard %+v", b)
		}
		for _, c := range s.targets[:i] {
			if b.box.Overlaps(c.box) {
				t.Fatal("overlapping targets", b, c)
			}
		}
	}
	for _, bpp := range []int{8, 16, 24, 32} {
		for _, rot := range []bool{false, true} {
			d := testDisplay(t, W, H)
			d.rotated = rot
			w := editorWindow{d: &monitor{screen: d}, depth: bpp, bpp: bpp, pad: 4, height: 990}
			s.SetGray(320, 175, color.Gray{Y: 0})
			r, stride, data := w.encode(s.Gray, fieldRect)
			if stride%4 != 0 || len(data) != stride*r.Dy() {
				t.Fatal("bad pixel stride")
			}
			if !rot && data[0] != 0 || rot && data[(r.Dx()-1)*bpp/8] != 0 {
				t.Fatal("wrong orientation")
			}
			if !rot && r.Max.Y > 990 || rot && r.Max.X > 990 {
				t.Fatal("keyboard covered")
			}
		}
	}
}

// Do not assume the restore target sorts ahead of the invalid test image.
func openTestOriginal(t *testing.T, m *model) {
	t.Helper()
	for i, p := range m.items() {
		if p.name == original {
			m.open(i)
			if m.selected != i {
				t.Fatal("could not open restore target")
			}
			return
		}
	}
	t.Fatal("restore target missing")
}

func savedOriginalTitle(t *testing.T, l *library) string {
	t.Helper()
	p, ok := reopen(t, l).find(original)
	if !ok {
		t.Fatal("restore target missing")
	}
	return p.title
}

func TestNativeModal(t *testing.T) {
	l := fixture(t)
	for _, action := range []string{"fallback", "back", "save"} {
		m := newModel(l, original, "默认壁纸")
		openTestOriginal(t, m)
		m.tap(hit{action: "rename"})
		k := m.keyboard
		f := fieldFor(k)
		s := f.render(nil)
		d := &monitor{keys: make(chan editEvent, 32), input: make(chan pointer, 12)}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		for _, c := range "月亮小猫12" {
			d.keys <- editEvent{action: "text", text: string(c)}
		}
		saw := false
		err := d.editLoop(ctx, m, f, s, func(screen *sheet, region image.Rectangle) error {
			if region != fieldRect {
				t.Fatal("full redraw while typing")
			}
			if string(k.title) != "月亮小猫12" {
				t.Fatal("dropped input")
			}
			saw = true
			for _, b := range screen.targets {
				if b.action != action {
					continue
				}
				p := b.box.Min.Add(b.box.Max).Div(2)
				for _, down := range []bool{true, false} {
					d.input <- pointer{p.X, p.Y, down, time.Now()}
				}
			}
			return nil
		})
		cancel()
		must(t, err)
		if !saw || m.dialog != "" {
			t.Fatal(action, m.dialog)
		}
		if action == "fallback" && (m.keyboard == nil || string(m.keyboard.title) != "月亮小猫12") {
			t.Fatal("lost draft")
		}
		if action != "save" && savedOriginalTitle(t, l) == "月亮小猫12" {
			t.Fatal("wrote unconfirmed changes")
		}
		if action == "save" && (savedOriginalTitle(t, l) != "月亮小猫12" || m.label != "月亮小猫12") {
			t.Fatal("save failed")
		}
	}
}

// A local X11 test server checks the protocol used by the real editor. No
// device input, system keyboard or actual wallpaper file is touched.
func TestNativeX11(t *testing.T) { allViews(t, checkNativeX11) }
func checkNativeX11(t *testing.T, view display, ww, hh int) {
	physicalTop := view.edgeY(1000)
	bounds := fmt.Sprintf("0:%d:%d:%d", physicalTop, view.Width, view.Height-physicalTop)
	if view.rotated {
		bounds = fmt.Sprintf("0:0:%d:%d", view.Height-physicalTop, view.Width)
	}

	t.Setenv("XAUTHORITY", filepath.Join(t.TempDir(), "unused"))
	left, right := net.Pipe()
	defer right.Close()
	right.SetDeadline(time.Now().Add(8 * time.Second))
	type result struct {
		focus          x.Window
		height         int
		typed, updated bool
	}
	done := make(chan result, 1)
	go func() {
		defer right.Close()
		state := result{focus: 11, height: view.Height}
		defer func() { done <- state }()
		if _, e := io.ReadFull(right, make([]byte, 12)); e != nil {
			return
		}
		info := x.SetupInfo{Status: 1, ProtocolMajorVersion: 11, ResourceIdBase: 0x200000, ResourceIdMask: 0x1fffff, MaximumRequestLength: 65535, RootsLen: 1, Roots: []x.ScreenInfo{{Root: 1, WidthInPixels: uint16(ww), HeightInPixels: uint16(hh), RootDepth: 8}}, PixmapFormatsLen: 1, PixmapFormats: []x.Format{{Depth: 8, BitsPerPixel: 8, ScanlinePad: 32}}}
		raw := info.Bytes()
		xgb.Put16(raw[6:], uint16((len(raw)-8)/4))
		right.Write(raw)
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
			reply := make([]byte, 32)
			reply[0] = 1
			xgb.Put16(reply[2:], uint16(seq))
			switch header[0] {
			case 1:
				id = x.Window(xgb.Get32(body))
			case 12:
				state.height = int(xgb.Get32(body[20:]))
				if view.rotated {
					state.height = int(xgb.Get32(body[16:]))
					if int(xgb.Get32(body[8:])) != view.Height-state.height || int(xgb.Get32(body[20:])) != view.Width {
						return
					}
				} else if int(xgb.Get32(body[16:])) != view.Width {
					return
				}
				if state.height != physicalTop && state.height != view.Height {
					return
				}
			case 42:
				state.focus = x.Window(xgb.Get32(body))
			case 43:
				xgb.Put32(reply[8:], uint32(state.focus))
				right.Write(reply)
			case 72:
				y, h := int(xgb.Get16(body[14:])), int(xgb.Get16(body[10:]))
				u, w := int(xgb.Get16(body[12:])), int(xgb.Get16(body[8:]))
				width, height := view.Width, state.height
				if view.rotated {
					width, height = height, width
				}
				if y+h > height || u+w > width {
					return
				}
				if !state.typed && y+h == height && state.height == physicalTop {
					state.typed = true
					ev := x.KeyPressEvent{Detail: 38, Event: id, SameScreen: true}
					right.Write(ev.Bytes())
				} else if state.typed && !state.updated && u > 0 && w < width {
					state.updated = true
					px, py := physical(view, 1000, 585)
					tap := x.ButtonPressEvent{Detail: 1, Event: id, RootX: px, RootY: py, SameScreen: true}
					for _, v := range []byte{4, 5} {
						b := tap.Bytes()
						b[0] = v
						right.Write(b)
					}
				}
			case 101:
				reply[1] = 1
				xgb.Put32(reply[4:], 1)
				reply = append(reply, 0, 0, 0, 0)
				xgb.Put32(reply[32:], 0x1000000+'猫')
				right.Write(reply)
			}
		}
	}()
	c, err := xgb.NewConnNet(left)
	must(t, err)
	d, err := attach(c)
	must(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	go d.events(ctx, cancel)
	l := fixture(t)
	m := newModel(l, original, "默认壁纸")
	openTestOriginal(t, m)
	m.tap(hit{action: "rename"})
	var actions []string
	open := false
	call := func(ctx context.Context, prop, val string) (string, error) {
		actions = append(actions, prop)
		switch prop {
		case "open":
			if val != kbOwner+":abc:1" {
				t.Fatal(val)
			}
			open = true
		case "show":
			if open {
				return "1", nil
			}
			return "0", nil
		case "appID":
			return kbOwner, nil
		case "bounds":
			return bounds, nil
		case "close":
			if val != kbOwner {
				t.Fatal("wrong owner")
			}
			open = false
		default:
			t.Fatal(prop)
		}
		return "", nil
	}
	err = d.nativeRename(ctx, m, call)
	d.close()
	must(t, err)
	state := <-done
	if !state.typed || !state.updated || state.focus != 11 || state.height != view.Height || open || !strings.Contains(strings.Join(actions, ","), "open,show,appID,bounds,appID,close") || savedOriginalTitle(t, l) != "猫" {
		t.Fatal(state, actions, m.label)
	}
}
