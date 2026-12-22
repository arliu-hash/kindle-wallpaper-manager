package main

import (
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func reopen(t *testing.T, l *library) *library {
	t.Helper()
	x, e := openLibrary(filepath.Dir(l.shelf))
	must(t, e)
	return x
}
func TestPlaylist(t *testing.T) {
	l := fixture(t)
	names := []string{"另一个.png", original, "测试一 张.PNG"}
	ok := func(string) error { return nil }
	fail := func(string) error { return errors.New("failed") }
	for _, bad := range [][]string{nil, {original}, {original, original}, {"../outside.jpg", original}, {"broken.png", original}} {
		if l.play(bad, "sequence", ok) == nil {
			t.Fatal("invalid selection", bad)
		}
	}
	var mode string
	must(t, l.play(names, "sequence", func(m string) error { mode = m; return nil }))
	if mode != "sequence" {
		t.Fatal(mode)
	}
	l = reopen(t, l)
	files, err := images(l.active, true)
	must(t, err)
	for i, n := range names {
		if !sameFile(filepath.Join(l.shelf, n), filepath.Join(l.active, files[i])) {
			t.Fatal("sequence", n)
		}
	}
	if !slices.Equal(l.rotation(), names) {
		t.Fatal(l.rotation())
	}
	if l.play(names[1:], "shuffle", fail) == nil {
		t.Fatal("failed enable")
	}
	l = reopen(t, l)
	check := func(want []string) {
		t.Helper()
		if got, ok := l.playing(); !ok || !slices.Equal(got, want) {
			t.Fatal("playback", got, want)
		}
	}
	check(names)
	if !slices.Equal(l.rotation(), names) || l.state.Mode != "sequence" {
		t.Fatal("saved group changed")
	}
	if l.remove(original, "sequence", fail) == nil {
		t.Fatal("expected rollback")
	}
	l = reopen(t, l)
	check(names)
	if len(l.sources(true)) != 0 || !slices.Equal(l.rotation(), names) {
		t.Fatal("remove rollback failed")
	}
	must(t, l.rename(original, "夜里的小猫 A1"))
	l = reopen(t, l)
	if p, _ := l.find(original); p.title != "夜里的小猫 A1" {
		t.Fatal(p)
	}
	if l.rename(original, "  ") == nil || l.rename(original, "1234567890123") == nil {
		t.Fatal("bad title")
	}
	must(t, l.remove(original, "sequence", ok))
	l = reopen(t, l)
	check([]string{names[0], names[2]})
	trash := l.sources(true)
	if len(trash) != 1 || trash[0].title != "夜里的小猫 A1" {
		t.Fatal(trash)
	}
	if n, e := l.bring(trash[0], true); e != nil || n != original {
		t.Fatal(e, n)
	}
	l = reopen(t, l)
	if p, _ := l.find(original); p.title != "夜里的小猫 A1" {
		t.Fatal("lost title")
	}
	if len(l.sources(true)) != 0 {
		t.Fatal("trash not empty")
	}
	check([]string{names[0], names[2]})
	must(t, l.play(names[1:], "shuffle", ok))
	must(t, l.remove(names[1], "shuffle", ok))
	check(names[2:])
	if !errors.Is(l.remove(names[2], "single", ok), errInUse) {
		t.Fatal("last active")
	}
	if _, ok := l.find(names[2]); !ok {
		t.Fatal("missing last")
	}
	if read(filepath.Join(l.active, "README.txt")) != "notes" {
		t.Fatal("unrelated file")
	}
	if backups, _ := filepath.Glob(filepath.Join(l.active, ".gallery-*/previous/*")); len(backups) != 0 {
		t.Fatal("leaked backups", backups)
	}
}
func TestImportAndTrash(t *testing.T) {
	l := fixture(t)
	dir := filepath.Join(filepath.Dir(l.shelf), "Wallpapers")
	must(t, os.Mkdir(dir, 0755))
	newPic := filepath.Join(dir, original)
	f, e := os.Create(newPic)
	must(t, e)
	im := image.NewGray(image.Rect(0, 0, 12, 12))
	im.SetGray(1, 1, color.Gray{Y: 80})
	must(t, png.Encode(f, im))
	must(t, f.Close())
	must(t, copyNew(filepath.Join(l.shelf, original), filepath.Join(dir, "dupe.png")))
	must(t, os.Symlink(newPic, filepath.Join(dir, "symlink.png")))
	items := l.sources(false)
	if len(items) != 1 || items[0].path != newPic {
		t.Fatal(items)
	}
	if _, e := l.bring(picture{path: "/tmp/other.png", name: "other.png"}, false); e == nil {
		t.Fatal("unknown input")
	}
	n, e := l.bring(items[0], false)
	must(t, e)
	if n == original || !sameFile(filepath.Join(l.shelf, n), newPic) || len(l.sources(false)) != 0 {
		t.Fatal("duplication or overwrite")
	}
	if _, e = l.bring(items[0], false); e == nil {
		t.Fatal("duplicate")
	}
	must(t, l.remove(n, "stock", func(string) error { return errors.New("must not turn on") }))
	if _, e = os.Stat(newPic); e != nil {
		t.Fatal("lost import source")
	}
}
func TestManagementScreens(t *testing.T) {
	dir := os.Getenv("PREVIEWS")
	d := t.TempDir()
	for _, n := range []string{"Wallpapers-PW6", "screensavers", "Pictures"} {
		must(t, os.Mkdir(filepath.Join(d, n), 0755))
	}
	populateGallery(t, d)
	writeTestPNG(t, filepath.Join(d, "Pictures", "示例图.png"), len(testNames))
	l, e := openLibrary(d)
	must(t, e)
	m := newModel(l, "shuffle", "随机轮换")
	ok := func(string) error { return nil }
	invoke := func(action string, index int) string {
		t.Helper()
		s := m.render()
		for i, b := range s.targets {
			if !b.box.In(s.Bounds()) {
				t.Fatal("offscreen", b)
			}
			for _, c := range s.targets[:i] {
				if b.box.Overlaps(c.box) {
					t.Fatalf("overlap %v %v", b, c)
				}
			}
		}
		for _, b := range s.targets {
			if b.action == action && b.index == index {
				p := b.box.Min.Add(b.box.Max).Div(2)
				return m.tap(s.lookup(p.X, p.Y))
			}
		}
		t.Fatalf("%s %d missing on %s %s", action, index, m.view, m.dialog)
		return ""
	}
	click := func(a string, i int) {
		t.Helper()
		if key := invoke(a, i); key != "" {
			t.Fatal(key)
		}
	}
	capture := func(name string) *image.Gray { g := m.render().Gray; save(t, dir, name, g); return g }
	click("rotate", 0)
	click("none", 0)
	click("sequence", 0)
	if m.dialog != "few" {
		t.Fatal(m.dialog)
	}
	click("cancel", 0)
	click("view", 1)
	click("view", 0)
	click("page", 1)
	click("view", 6)
	click("page", -1)
	click("view", 0)
	click("view", 3)
	if !slices.Equal(m.picks, []string{testNames[1], testNames[6], original}) {
		t.Fatal(m.picks)
	}
	rot := capture("rotate")
	click("sequence", 0)
	capture("sequence")
	click("cancel", 0)
	click("shuffle", 0)
	capture("shuffle")
	if invoke("confirm", 0) != "shuffle" {
		t.Fatal("shuffle")
	}
	click("all", 0)
	if len(m.picks) != 12 {
		t.Fatal(m.picks)
	}
	click("back", 0)
	click("manage", 0)
	manage := capture("manage")
	click("view", 1)
	click("rename", 0)
	for _, c := range "mao" {
		click("char", int(c))
	}
	keyboard := capture("rename")
	click("more", 1)
	click("more", -1)
	click("candidate", int('猫'))
	click("en", 0)
	click("upper", 0)
	click("char", int('A'))
	click("num", 0)
	click("char", int('3'))
	click("save", 0)
	if m.lib.items[1].title != "猫A3" {
		t.Fatal(m.lib.items[1].title)
	}
	click("remove", 0)
	capture("remove")
	click("cancel", 0)
	click("remove", 0)
	must(t, m.edit(invoke("confirm", 0), ok))
	click("trash", 0)
	capture("trash")
	click("view", 0)
	must(t, m.edit(invoke("bring", 0), ok))
	if m.lib.items[1].title != "猫A3" {
		t.Fatal("title lost")
	}
	click("import", 0)
	capture("import")
	click("view", 0)
	must(t, m.edit(invoke("bring", 0), ok))
	if m.page != 2 || len(l.items) != 13 || !strings.HasPrefix(l.items[12].title, "示例") {
		t.Fatal(l.items)
	}
	if dir != "" {
		montage := image.NewGray(image.Rect(0, 0, 1326, 607))
		draw.Draw(montage, montage.Bounds(), image.NewUniform(color.Gray{212}), image.Point{}, draw.Src)
		for i, g := range []*image.Gray{rot, manage, keyboard} {
			a := image.Pt(15+437*i, 23)
			r := image.Rect(0, 0, 420, 560).Add(a)
			draw.Draw(montage, r, scale(g, 420, 560, nil), image.Point{}, draw.Src)
		}
		save(t, dir, "management", montage)
	}
}
