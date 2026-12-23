package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unicode/utf16"

	"local/pw6gallery/internal/panel"
)

func TestProfilesAndSourcePreservation(t *testing.T) {
	dir := t.TempDir()
	src := image.NewNRGBA(image.Rect(0, 0, 3, 4))
	src.SetNRGBA(1, 1, color.NRGBA{R: 255, A: 123})
	var buf bytes.Buffer
	if err := png.Encode(&buf, src); err != nil {
		t.Fatal(err)
	}
	for _, p := range panel.Profiles {
		t.Run(p.ID, func(t *testing.T) {
			// Different presets may generate identical files. Each case gets a
			// fresh directory with the original picture occupying the output name.
			folder := filepath.Join(dir, p.ID)
			if e := os.Mkdir(folder, 0700); e != nil {
				t.Fatal(e)
			}
			name := filepath.Join(folder, "原 图.png")
			if e := os.WriteFile(name, buf.Bytes(), 0600); e != nil {
				t.Fatal(e)
			}
			b, e := prepare(name, options{device: p})
			if e != nil {
				t.Fatal(e)
			}
			im, e := png.Decode(bytes.NewReader(b))
			if e != nil || im.Bounds().Size() != image.Pt(p.Width, p.Height) {
				t.Fatal(p.ID, e)
			}
			c := color.NRGBAModel.Convert(im.At(p.Width/2, p.Height*3/8)).(color.NRGBA)
			if c.A < 120 || c.A > 124 {
				t.Fatal(c)
			}
			if p.Color {
				if c.R != 255 || c.G != 0 || c.B != 0 {
					t.Fatal(c)
				}
			} else if c.R != c.G || c.G != c.B {
				t.Fatal(c)
			}
			path, added, e := saveUnique(folder, outputStem(name), b)
			if e != nil || !added || path == name {
				t.Fatal(path, e)
			}
			second, added, e := saveUnique(folder, outputStem(name), b)
			if e != nil || added || path != second {
				t.Fatal(second, e)
			}
			after, e := os.ReadFile(name)
			if e != nil || !bytes.Equal(buf.Bytes(), after) {
				t.Fatal("source changed")
			}
		})
	}
	if _, ok := panel.Lookup("unknown"); ok {
		t.Fatal("unsupported device accepted")
	}
}

func TestFitCropInkAndJPEG(t *testing.T) {
	p := panel.Profile{Width: 6, Height: 8}
	src := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	for x := 0; x < 2; x++ {
		src.SetNRGBA(x, 0, color.NRGBA{255, 255, 255, 255})
		src.SetNRGBA(x, 1, color.NRGBA{0, 0, 0, 120})
	}
	fit := render(src, options{device: p})
	if fit.NRGBAAt(0, 0).A != 0 || fit.NRGBAAt(0, 1).A != 255 || fit.NRGBAAt(3, 7).A != 0 {
		t.Fatal("fit")
	}
	crop := render(src, options{device: p, crop: true})
	if crop.NRGBAAt(0, 0).A != 255 || crop.NRGBAAt(5, 7).A != 120 {
		t.Fatal("crop")
	}
	ink := render(src, options{device: p, ink: true})
	if ink.NRGBAAt(1, 1).A != 0 || ink.NRGBAAt(1, 6).A != 120 {
		t.Fatal("ink")
	}
	name := filepath.Join(t.TempDir(), "picture.jpg")
	var buf bytes.Buffer
	if e := jpeg.Encode(&buf, src, nil); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(name, buf.Bytes(), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := prepare(name, options{device: p}); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(name, []byte("bad data"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := prepare(name, options{device: p}); e == nil {
		t.Fatal("invalid data")
	}
}

func TestExplorerSelection(t *testing.T) {
	if outputStem("CON.jpg") != "WP-CON" || outputStem(".hidden.png") != "hidden" {
		t.Fatal("unsafe name")
	}
	enc := func(s string) []uint16 { return utf16.Encode([]rune(s)) }
	one := filepath.Join("folder", "one photo.png")
	if !slices.Equal(selected(enc(one+"\x00\x00")), []string{one}) {
		t.Fatal("single path")
	}
	if !slices.Equal(selected(enc("folder\x00one photo.png\x00书.jpg\x00\x00")), []string{one, filepath.Join("folder", "书.jpg")}) {
		t.Fatal("multiple paths")
	}
}

func TestColorsoftRGBAndInk(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 4, 1))
	src.SetNRGBA(0, 0, color.NRGBA{255, 0, 0, 123})
	src.SetNRGBA(1, 0, color.NRGBA{255, 255, 255, 255})
	src.SetNRGBA(2, 0, color.NRGBA{255, 128, 128, 255})
	src.SetNRGBA(3, 0, color.NRGBA{0, 0, 255, 0})
	for _, id := range []string{"kc", "kc2"} {
		p, ok := panel.Lookup(id)
		if !ok {
			t.Fatal(id)
		}
		p.Width, p.Height = 4, 1
		plain := render(src, options{device: p})
		ink := render(src, options{device: p, ink: true})
		for _, xx := range []int{0, 1, 2} {
			if plain.NRGBAAt(xx, 0) != src.NRGBAAt(xx, 0) {
				t.Fatal("changed color", xx, plain.NRGBAAt(xx, 0))
			}
		}
		if ink.NRGBAAt(0, 0) != src.NRGBAAt(0, 0) || ink.NRGBAAt(1, 0).A != 0 || ink.NRGBAAt(2, 0) != (color.NRGBA{255, 0, 0, 127}) || ink.NRGBAAt(3, 0).A != 0 {
			t.Fatal("broken alpha", ink.Pix)
		}
		p.Width, p.Height = 8, 2
		if c := render(src, options{device: p}).NRGBAAt(5, 0); c.B >= c.R || c.A == 255 || c.A == 0 {
			t.Fatal("transparent edge contaminated", c)
		}
	}
}

func TestExportPaths(t *testing.T) {
	for _, p := range panel.Profiles {
		last := "Wallpapers-PW6"
		if p.ExportOnly {
			last = "Export"
		}
		if got := defaultOutput("home", p); got != filepath.Join("home", "Kindle-Wallpapers", p.ID, last) {
			t.Fatal(got)
		}
	}
}
