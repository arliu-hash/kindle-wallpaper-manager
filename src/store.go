package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// The optional restore target is supplied by the user.
const original = "default.png"

type picture struct {
	name, title string
	bad         bool
	path        string
}
type library struct {
	shelf, active string
	items         []picture
	state         settings
}

func images(dir string, all bool) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var r []string
	for _, e := range entries {
		name := e.Name()
		if !e.Type().IsRegular() || strings.HasPrefix(name, ".") {
			continue
		}
		switch strings.ToLower(filepath.Ext(name)) {
		case ".png", ".jpg", ".jpeg":
		default:
			continue
		}
		if strings.ContainsAny(name, "\r\n") {
			if all {
				return nil, errors.New("unsupported line break in current wallpaper name")
			}
			continue
		}
		r = append(r, name)
	}
	return r, nil
}
func openLibrary(root string) (*library, error) {
	l := &library{shelf: filepath.Join(root, "Wallpapers-PW6"), active: filepath.Join(root, "screensavers")}
	for _, p := range []string{l.shelf, l.active} {
		if st, err := os.Lstat(p); err != nil || !st.IsDir() {
			return nil, fmt.Errorf("missing directory %s", p)
		}
	}
	if err := l.load(); err != nil {
		return nil, err
	}
	if err := l.refresh(); err != nil {
		return nil, err
	}
	return l, nil
}
func (l *library) refresh() error {
	names, err := images(l.shelf, false)
	if err != nil {
		return err
	}
	l.items = nil
	for _, name := range names {
		item := picture{name: name, path: filepath.Join(l.shelf, name)}
		if custom := l.state.Titles[name]; custom != "" {
			item.title = custom
		}
		if item.title == "" {
			item.title = displayName(name)
		}
		l.items = append(l.items, item)
	}
	for i := range l.items {
		if l.items[i].title == "" {
			l.items[i].title = fmt.Sprintf("壁纸 %02d", i+1)
		}
	}
	return nil
}

func readImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > 24<<20 {
		return nil, errors.New("invalid size")
	}
	cfg, kind, err := image.DecodeConfig(f)
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 8192 || cfg.Height > 8192 || int64(cfg.Width)*int64(cfg.Height) > 12500000 || (kind != "png" && kind != "jpeg") {
		return nil, errors.New("unsupported picture")
	}
	if _, err = f.Seek(0, 0); err != nil {
		return nil, err
	}
	im, _, err := image.Decode(f)
	return im, err
}
func identical(a, b string) bool {
	x, err := os.Open(a)
	if err != nil {
		return false
	}
	defer x.Close()
	y, err := os.Open(b)
	if err != nil {
		return false
	}
	defer y.Close()
	left, right := make([]byte, 65536), make([]byte, 65536)
	for {
		n, e := x.Read(left)
		m, f := y.Read(right)
		if n != m || !bytes.Equal(left[:n], right[:m]) {
			return false
		}
		if e != nil || f != nil {
			return e == io.EOF && f == io.EOF
		}
	}
}
func copyNew(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if err == nil {
		err = out.Sync()
	}
	if e := out.Close(); err == nil {
		err = e
	}
	if err == nil && !identical(src, dst) {
		return errors.New("readback mismatch")
	}
	return err
}

// Only top-level pictures are read by the existing daemon. Stage the next set
// below that directory, leaving the running selection usable while copying.
func (l *library) switchTo(names []string, enable func() error, ordered bool) error {
	if len(names) == 0 {
		return errors.New("empty selection")
	}
	before, err := images(l.active, true)
	if err != nil {
		return err
	}
	work, err := os.MkdirTemp(l.active, ".gallery-")
	if err != nil {
		return err
	}
	stage, backup := filepath.Join(work, "stage"), filepath.Join(work, "previous")
	defer os.Remove(work) // succeeds only after both children are empty and removed
	if err = os.Mkdir(stage, 0755); err != nil {
		return err
	}
	defer os.RemoveAll(stage) // only this invocation's scratch copies
	if err = os.Mkdir(backup, 0755); err != nil {
		return err
	}
	defer os.Remove(backup)
	var total int64
	dest := make([]string, len(names))
	for i, n := range names {
		if filepath.Base(n) != n || strings.ContainsAny(n, "\r\n") || strings.HasPrefix(n, ".") {
			return errors.New("bad name")
		}
		src := filepath.Join(l.shelf, n)
		st, e := os.Lstat(src)
		if e != nil || !st.Mode().IsRegular() {
			return errors.New("unavailable image")
		}
		total += st.Size()
		if total > 192<<20 {
			return errors.New("selection too large")
		}
		// A shuffle batch was already decoded when invalid files were filtered.
		if len(names) == 1 {
			if _, e = readImage(src); e != nil {
				return e
			}
		}
		dest[i] = n
		if ordered {
			dest[i] = fmt.Sprintf("pw6-%06d%s", i+1, strings.ToLower(filepath.Ext(n)))
		}
		if e = copyNew(src, filepath.Join(stage, dest[i])); e != nil {
			return e
		}
	}
	var moved, placed []string
	rollback := func(cause error) error {
		for _, n := range placed {
			if e := os.Rename(filepath.Join(l.active, n), filepath.Join(stage, n)); e != nil {
				cause = errors.Join(cause, e)
			}
		}
		for _, n := range moved {
			if e := os.Rename(filepath.Join(backup, n), filepath.Join(l.active, n)); e != nil {
				cause = errors.Join(cause, e)
			}
		}
		return cause
	}
	for _, n := range before {
		if err = os.Rename(filepath.Join(l.active, n), filepath.Join(backup, n)); err != nil {
			return rollback(err)
		}
		moved = append(moved, n)
	}
	for _, n := range dest {
		if err = os.Rename(filepath.Join(stage, n), filepath.Join(l.active, n)); err != nil {
			return rollback(err)
		}
		placed = append(placed, n)
	}
	if err = enable(); err != nil {
		return rollback(err)
	}
	// Preserve any user photo that does not already have an identical library copy.
	for _, n := range moved {
		b := filepath.Join(backup, n)
		if l.hasCopy(b) {
			os.Remove(b)
		}
	}
	return nil
}
func (l *library) apply(key string, enable, disable func() error) error {
	if key == "stock" {
		return disable()
	}
	// Remember the original plug-in selection on the first switch to a single photo.
	if key != "shuffle" && len(l.state.Order) == 0 {
		if names, ok := l.playing(); ok && len(names) > 1 {
			l.state.Order = names
			if e := l.save(); e != nil {
				l.state.Order = nil
				return e
			}
		}
	}
	if key == "restore" {
		key = original
	}
	var names []string
	for _, p := range l.items {
		if key == "shuffle" {
			if p.bad {
				continue
			}
			if _, err := readImage(filepath.Join(l.shelf, p.name)); err != nil {
				continue
			}
		} else if p.name != key {
			continue
		}
		names = append(names, p.name)
	}
	if key == "shuffle" && len(names) < 2 {
		return errors.New("not enough valid images")
	}
	return l.switchTo(names, enable, false)
}
func (l *library) current(running bool, mode string) (string, string) {
	if !running {
		return "stock", "系统锁屏"
	}
	list, _ := images(l.active, true)
	if len(list) > 1 {
		if mode == "shuffle" {
			return "shuffle", "随机轮换"
		}
		return "sequence", "顺序轮换"
	}
	if len(list) == 1 {
		for _, p := range l.items {
			if p.name == list[0] {
				return p.name, p.title
			}
		}
	}
	return "", "自定义锁屏"
}

var idleTimeout = 120 * time.Second
