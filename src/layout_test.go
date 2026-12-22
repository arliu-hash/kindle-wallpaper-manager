package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func must(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func save(t *testing.T, dir, name string, g image.Image) {
	if dir == "" {
		return
	}
	f, e := os.Create(filepath.Join(dir, name+".png"))
	must(t, e)
	defer f.Close()
	must(t, png.Encode(f, g))
}

// Use a deterministic two-page library. ReadDir orders the names lexically.
var testNames = [...]string{
	"a.png", "b.png", "c.png", original, "e.png", "f.png",
	"g.png", "h.png", "i.png", "j.png", "k.png", "l.png",
}

func writeTestPNG(t *testing.T, path string, seed int) {
	t.Helper()
	im := image.NewNRGBA(image.Rect(0, 0, 32, 48))
	im.SetNRGBA(8, 12, color.NRGBA{R: byte(seed), A: 128})
	f, err := os.Create(path)
	must(t, err)
	must(t, png.Encode(f, im))
	must(t, f.Close())
}

func populateGallery(t *testing.T, root string) {
	t.Helper()
	for i, name := range testNames {
		writeTestPNG(t, filepath.Join(root, "Wallpapers-PW6", name), i)
	}
}

func TestGallery(t *testing.T) {
	dir := os.Getenv("PREVIEWS")
	root := t.TempDir()
	for _, s := range []string{"screensavers", "Wallpapers-PW6"} {
		must(t, os.Mkdir(filepath.Join(root, s), 0755))
	}
	populateGallery(t, root)
	lib, e := openLibrary(root)
	must(t, e)
	m := newModel(lib, original, "默认壁纸")
	if m.pages() != 2 || len(lib.items) != 12 {
		t.Fatal("pages")
	}
	first := m.render()
	save(t, dir, "gallery", first.Gray)
	click := func(x, y int, want string) *sheet {
		screen := m.render()
		b := screen.lookup(x, y)
		if b.action != want {
			t.Fatalf("expected %s got %v", want, b)
		}
		m.tap(b)
		return m.render()
	}
	second := click(940, 1395, "page")
	save(t, dir, "second", second.Gray)
	click(307, 1400, "page")
	detail := click(611, 450, "view")
	save(t, dir, "preview", detail.Gray)
	paper := click(1142, 65, "paper")
	save(t, dir, "paper", paper.Gray)
	if m.selected != 1 || !m.book || m.tap(paper.lookup(502, 1540)) != testNames[1] {
		t.Fatal("selection")
	}
	click(1177, 717, "step")
	click(95, 71, "back")
	for _, b := range first.targets {
		switch b.action {
		case "restore", "shuffle", "stock":
			m.tap(b)
			modal := m.render()
			save(t, dir, b.action, modal.Gray)
			if modal.lookup(693, 322).action != "" || m.tap(modal.lookup(888, 923)) != b.action {
				t.Fatal("modal leak")
			}
			m.tap(b)
			m.tap(m.render().lookup(311, 977))
			if m.dialog != "" {
				t.Fatal("cancel")
			}
		}
	}
	for _, label := range []string{"随机轮换", "顺序轮换", "系统锁屏", "自定义锁屏", "壁纸 13"} {
		m.label = label
		m.render()
	}
	for _, msg := range []string{"bad", "error"} {
		m.dialog = msg
		m.render()
	}
	for _, p := range lib.items {
		if p.bad {
			t.Fatal(p.name)
		}
	}
	// Check file copying and alpha preservation.
	must(t, copyNew(filepath.Join(lib.shelf, original), filepath.Join(lib.active, original)))
	on := func() error { return nil }
	must(t, lib.apply(testNames[1], on, on))
	if !identical(filepath.Join(lib.active, testNames[1]), filepath.Join(lib.shelf, testNames[1])) {
		t.Fatal("alpha")
	}
	must(t, lib.apply("shuffle", on, on))
	list, e := images(lib.active, true)
	must(t, e)
	if len(list) != 12 {
		t.Fatal(list)
	}
	must(t, lib.apply("restore", on, on))
	if id, _ := lib.current(true, "shuffle"); id != original {
		t.Fatal(id)
	}
	if dir != "" {
		montage := image.NewGray(image.Rect(0, 0, 1326, 607))
		draw.Draw(montage, montage.Bounds(), image.NewUniform(color.Gray{212}), image.Point{}, draw.Src)
		for i, g := range []*image.Gray{first.Gray, detail.Gray, paper.Gray} {
			a := image.Pt(15+437*i, 23)
			r := image.Rect(0, 0, 420, 560).Add(a)
			draw.Draw(montage, r, scale(g, 420, 560, nil), image.Point{}, draw.Src)
		}
		save(t, dir, "overview", montage)
	}
}
