package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

const stateFile = ".pw6-library.json"
const binName = ".pw6-trash"

type settings struct {
	Titles map[string]string
	Order  []string
	Mode   string
}

var errInUse = errors.New("last active image")
var errConflict = errors.New("already present")
var errMissing = errors.New("missing source")
var errInvalid = errors.New("invalid title")
var errChanged = errors.New("active set differs")

func atomicWrite(path string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".pw6-tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(b); err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
func (l *library) load() error {
	file := filepath.Join(l.shelf, stateFile)
	if st, err := os.Lstat(file); err == nil && (!st.Mode().IsRegular() || st.Size() > 4<<20) {
		return errors.New("invalid library data")
	}
	b, err := os.ReadFile(file)
	if err == nil {
		if err = json.Unmarshal(b, &l.state); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if l.state.Titles == nil {
		l.state.Titles = map[string]string{}
	}
	return nil
}
func (l *library) save() error {
	b, e := json.Marshal(l.state)
	if e != nil {
		return e
	}
	return atomicWrite(filepath.Join(l.shelf, stateFile), b)
}
func displayName(name string) string {
	s := strings.TrimSpace(strings.TrimSuffix(name, filepath.Ext(name)))
	for _, c := range s {
		if !hasGlyph(c) {
			return ""
		}
	}
	return s
}
func (l *library) find(name string) (picture, bool) {
	for _, p := range l.items {
		if p.name == name {
			return p, true
		}
	}
	return picture{}, false
}
func (l *library) rename(name, title string) error {
	title = strings.TrimSpace(title)
	if _, ok := l.find(name); !ok {
		return errMissing
	}
	if title == "" || utf8.RuneCountInString(title) > 12 {
		return errInvalid
	}
	for _, c := range title {
		if !hasGlyph(c) {
			return errInvalid
		}
	}
	prev := l.state.Titles[name]
	l.state.Titles[name] = title
	if e := l.save(); e != nil {
		l.state.Titles[name] = prev
		return e
	}
	for i := range l.items {
		if l.items[i].name == name {
			l.items[i].title = title
		}
	}
	return nil
}

func sameFile(a, b string) bool {
	st, e := os.Lstat(a)
	if e != nil || !st.Mode().IsRegular() {
		return false
	}
	other, e := os.Lstat(b)
	return e == nil && other.Mode().IsRegular() && st.Size() == other.Size() && identical(a, b)
}
func (l *library) hasCopy(path string) bool {
	for _, p := range l.items {
		if sameFile(p.path, path) {
			return true
		}
	}
	// Also cover an active wallpaper just moved to the recycle bin.
	for _, p := range l.sources(true) {
		if sameFile(p.path, path) {
			return true
		}
	}
	return false
}

// Resolve pre-upgrade groups as well as numbered lock-screen copies. Only
// consider a copy managed when its bytes actually match a library image.
func (l *library) playing() ([]string, bool) {
	names, e := images(l.active, true)
	if e != nil {
		return nil, false
	}
	var out []string
	for _, n := range names {
		path := filepath.Join(l.active, n)
		if p, ok := l.find(n); ok && sameFile(p.path, path) {
			out = append(out, n)
			continue
		}
		matched := false
		for _, p := range l.items {
			if !slices.Contains(out, p.name) && sameFile(p.path, path) {
				out = append(out, p.name)
				matched = true
				break
			}
		}
		if !matched {
			return out, false
		}
	}
	return out, true
}
func (l *library) rotation() []string {
	var list []string
	for _, n := range l.state.Order {
		if _, ok := l.find(n); ok && !slices.Contains(list, n) {
			list = append(list, n)
		}
	}
	if len(list) == 0 {
		if playing, ok := l.playing(); ok && len(playing) > 1 {
			return playing
		}
	}
	return list
}
func (l *library) play(order []string, mode string, enable func(string) error) error {
	if (mode != "sequence" && mode != "shuffle") || len(order) < 2 {
		return errors.New("invalid rotation")
	}
	used := map[string]bool{}
	for _, name := range order {
		p, ok := l.find(name)
		if used[name] || !ok || p.bad {
			return errMissing
		}
		used[name] = true
		if _, err := readImage(p.path); err != nil {
			return err
		}
	}
	prev := l.state
	return l.switchTo(order, func() error {
		l.state.Order = slices.Clone(order)
		l.state.Mode = mode
		if err := l.save(); err != nil {
			l.state = prev
			return err
		}
		if err := enable(mode); err != nil {
			l.state = prev
			return errors.Join(err, l.save())
		}
		return nil
	}, true)
}
func (l *library) sources(trash bool) []picture {
	base := filepath.Dir(l.shelf)
	dirs := []string{"Wallpapers", "Pictures", "Download", "Downloads", "documents", ".", "screensavers"}
	if trash {
		base = l.shelf
		dirs = []string{binName}
	}
	var list []picture
	for _, dir := range dirs {
		d := filepath.Join(base, dir)
		if st, e := os.Lstat(d); e != nil || !st.IsDir() {
			continue
		}
		names, e := images(d, false)
		if e != nil {
			continue
		}
		for _, n := range names {
			path := filepath.Join(d, n)
			if !trash {
				exists := false
				for _, p := range l.items {
					if sameFile(p.path, path) {
						exists = true
						break
					}
				}
				if exists {
					continue
				}
				for _, p := range list {
					if sameFile(p.path, path) {
						exists = true
						break
					}
				}
				if exists {
					continue
				}
			}
			title := displayName(n)
			if trash && l.state.Titles[binName+"/"+n] != "" {
				title = l.state.Titles[binName+"/"+n]
			}
			if title == "" {
				title = fmt.Sprintf("图片 %02d", len(list)+1)
			}
			list = append(list, picture{name: n, title: title, path: path})
		}
	}
	return list
}
func freePath(dir, name string) (string, error) {
	if name != filepath.Base(name) || strings.HasPrefix(name, ".") || strings.ContainsAny(name, "\r\n\\") {
		return "", errMissing
	}
	ext := filepath.Ext(name)
	for i := 1; i <= 10000; i++ {
		n := name
		if i > 1 {
			n = fmt.Sprintf("%s-%d%s", strings.TrimSuffix(name, ext), i, ext)
		}
		path := filepath.Join(dir, n)
		if _, e := os.Lstat(path); os.IsNotExist(e) {
			return path, nil
		} else if e != nil {
			return "", e
		}
	}
	return "", errConflict
}
func (l *library) bring(p picture, trash bool) (string, error) {
	// Only import a currently listed, local regular file.
	if !slices.ContainsFunc(l.sources(trash), func(q picture) bool { return p.path == q.path && p.name == q.name }) {
		return "", errMissing
	}
	if _, e := readImage(p.path); e != nil {
		return "", e
	}
	for _, q := range l.items {
		if sameFile(q.path, p.path) {
			return "", errConflict
		}
	}
	dst, e := freePath(l.shelf, p.name)
	if e != nil {
		return "", e
	}
	name := filepath.Base(dst)
	if trash {
		if e = os.Rename(p.path, dst); e != nil {
			return "", e
		}
		key := binName + "/" + p.name
		old := l.state.Titles[key]
		if old != "" {
			l.state.Titles[name] = old
		}
		delete(l.state.Titles, key)
		if e = l.save(); e != nil {
			l.state.Titles[key] = old
			delete(l.state.Titles, name)
			return "", errors.Join(e, os.Rename(dst, p.path))
		}
	} else {
		stage, e := os.MkdirTemp(l.shelf, ".import-")
		if e != nil {
			return "", e
		}
		defer os.RemoveAll(stage)
		temp := filepath.Join(stage, "new")
		if e = copyNew(p.path, temp); e != nil {
			return "", e
		}
		if _, e = os.Lstat(dst); !os.IsNotExist(e) {
			return "", errConflict
		}
		if e = os.Rename(temp, dst); e != nil {
			return "", e
		}
	}
	return name, l.refresh()
}

// A reversible removal always keeps a copy. A live rotation is rebuilt without
// the removed file. The last active picture needs a replacement first.
func (l *library) remove(name, current string, enable func(string) error) error {
	p, ok := l.find(name)
	if !ok {
		return errMissing
	}
	if st, e := os.Lstat(p.path); e != nil || !st.Mode().IsRegular() {
		return errMissing
	}
	var remaining []string
	rebuild := false
	if current != "stock" {
		running, matched := l.playing()
		if !matched {
			return errChanged
		}
		if i := slices.Index(running, name); i >= 0 {
			if len(running) == 1 {
				return errInUse
			}
			remaining = slices.Delete(running, i, i+1)
			rebuild = true
		}
	}
	bin := filepath.Join(l.shelf, binName)
	if e := os.Mkdir(bin, 0755); e != nil && !os.IsExist(e) {
		return e
	}
	if st, e := os.Lstat(bin); e != nil || !st.IsDir() {
		return errMissing
	}
	dst, e := freePath(bin, name)
	if e != nil {
		return e
	}
	if e = os.Rename(p.path, dst); e != nil {
		return e
	}
	key := binName + "/" + filepath.Base(dst)
	prev := l.state
	l.state.Titles = make(map[string]string, len(prev.Titles)+1)
	for k, v := range prev.Titles {
		if k != name {
			l.state.Titles[k] = v
		}
	}
	l.state.Titles[key] = p.title
	l.state.Order = slices.DeleteFunc(slices.Clone(prev.Order), func(n string) bool { return n == name })
	if rebuild {
		l.state.Order = slices.Clone(remaining)
		l.state.Mode = current
	}
	if e = l.save(); e == nil && rebuild {
		if len(remaining) == 1 {
			e = l.switchTo(remaining, func() error { return enable("single") }, false)
		} else {
			e = l.play(remaining, current, enable)
		}
	}
	if e != nil {
		l.state = prev
		return errors.Join(e, os.Rename(dst, p.path), l.save())
	}
	return l.refresh()
}
