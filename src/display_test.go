package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"testing"
)

func testDisplay(t *testing.T, w, h int) display {
	t.Helper()
	d, e := newDisplay(w, h)
	must(t, e)
	return d
}
func allViews(t *testing.T, test func(*testing.T, display, int, int)) {
	t.Helper()
	for _, p := range [][2]int{{1272, 1696}, {1236, 1648}, {1072, 1448}, {1264, 1680}} {
		for _, r := range []bool{false, true} {
			a, b := p[0], p[1]
			if r {
				a, b = b, a
			}
			t.Run(fmt.Sprintf("%dx%d", a, b), func(t *testing.T) {
				d := testDisplay(t, a, b)
				if d.Width != p[0] || d.Height != p[1] || d.rotated != r {
					t.Fatal(d)
				}
				test(t, d, a, b)
			})
		}
	}
}
func physical(d display, x, y int) (int16, int16) {
	x = d.content.Min.X + x*d.content.Dx()/W
	y = d.content.Min.Y + y*d.content.Dy()/H
	if d.rotated {
		return int16(d.Height - y - 1), int16(x)
	}
	return int16(x), int16(y)
}

func TestDisplayGeometry(t *testing.T) {
	for _, dims := range [][2]int{{0, 0}, {1072, 1696}, {600, 800}, {758, 1024}, {1263, 1680}, {1860, 2480}, {1448, 1071}} {
		if _, err := newDisplay(dims[0], dims[1]); err == nil {
			t.Fatal("unexpected profile", dims)
		}
	}
	allViews(t, func(t *testing.T, d display, a, b int) {
		if d.Width == 1072 && d.content != image.Rect(0, 9, 1072, 1438) {
			t.Fatal(d)
		}
		if d.Width == 1264 && d.content != image.Rect(2, 0, 1262, 1680) {
			t.Fatal(d)
		}
		for _, p := range [][2]int{{-1, 0}, {a, 0}, {0, -1}, {0, b}} {
			if u, v := d.point(p[0], p[1]); u != -1 || v != -1 {
				t.Fatal("accepted out of bounds")
			}
		}
		if d.Width == 1072 || d.Width == 1264 {
			if u, _ := d.point(0, 0); u != -1 {
				t.Fatal("accepted margin")
			}
		}
		s := newSheet()
		for i := range s.Pix {
			s.Pix[i] = byte(i * 31)
		}
		frame := d.raster(s.Gray, s.Bounds(), d.Height)
		if frame.Bounds() != image.Rect(0, 0, d.Width, d.Height) {
			t.Fatal(frame.Bounds())
		}
		if d.Width == W && !bytes.Equal(s.Pix, frame.Pix) {
			t.Fatal("PW6 changed")
		}
		if d.Width == 1072 && (frame.GrayAt(300, 8).Y != 255 || frame.GrayAt(300, 1438).Y != 255) {
			t.Fatal("missing margin")
		}
		if d.Width == 1264 {
			for _, column := range []int{0, 1, 1262, 1263} {
				if frame.GrayAt(column, 840).Y != 255 {
					t.Fatal("painted side margin")
				}
			}
			px, py := physical(d, 636, 848)
			if i, j := d.point(int(px), int(py)); abs(i-636) > 1 || abs(j-848) > 1 {
				t.Fatal("off-center touch", i, j)
			}
		}
		var buf bytes.Buffer
		must(t, (&png.Encoder{CompressionLevel: png.NoCompression}).Encode(&buf, frame))
		cfg, e := png.DecodeConfig(&buf)
		must(t, e)
		if cfg.Width != d.Width || cfg.Height != d.Height {
			t.Fatal(cfg)
		}
		partial := d.raster(s.Gray, fieldRect, d.edgeY(850))
		if partial.Bounds().Empty() || partial.Bounds().Max.Y > d.edgeY(850) {
			t.Fatal(partial.Bounds())
		}
		for y := partial.Rect.Min.Y; y < partial.Rect.Max.Y; y++ {
			for x := partial.Rect.Min.X; x < partial.Rect.Max.X; x++ {
				if partial.GrayAt(x, y) != frame.GrayAt(x, y) {
					t.Fatal("dirty region drift")
				}
			}
		}
		m := newModel(fixture(t), original, "")
		for _, view := range []string{"", "manage", "rotate"} {
			m.view = view
			screen := m.render()
			for _, h := range screen.targets {
				c := h.box.Min.Add(h.box.Max).Div(2)
				x, y := physical(d, c.X, c.Y)
				if got := screen.lookup(d.point(int(x), int(y))); got != h {
					t.Fatalf("misaligned %v got %v", h, got)
				}
			}
		}
		if _, e := d.panelHeight("0:250:999:500"); e == nil {
			t.Fatal("panel too short")
		}
		if _, e := d.panelHeight(""); (e == nil) != (d.Width == W) {
			t.Fatal("unavailable bounds fallback")
		}
		if d.Width == 1072 {
			if v, e := d.panelHeight("0:951:1072:497"); e != nil || v != 951 {
				t.Fatal("K11 LIPC")
			}
		}
	})
}
