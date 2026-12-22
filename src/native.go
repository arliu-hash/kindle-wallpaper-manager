package main

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"log"
	"os/exec"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	x "github.com/jezek/xgb/xproto"
)

const kbService = "com.lab126.keyboard"
const kbOwner = "com.pw6.gallery"

// Only the system keyboard's public show/open/close/geometry properties are
// needed. Do not change languages, global settings or another client's keyboard.
type kbCall func(context.Context, string, string) (string, error)

func lipcKeyboard(ctx context.Context, prop, value string) (string, error) {
	child, stop := context.WithTimeout(ctx, 900*time.Millisecond)
	defer stop()
	cmd := exec.CommandContext(child, "lipc-get-prop", kbService, prop)
	if value != "" {
		cmd = exec.CommandContext(child, "lipc-set-prop", "-s", kbService, prop, value)
	}
	out, err := cmd.Output()
	return strings.Trim(strings.TrimSpace(string(out)), "[]"), err
}

type kbSession struct {
	call   kbCall
	opened bool
}

func (kb *kbSession) start(ctx context.Context) error {
	shown, err := kb.call(ctx, "show", "")
	if err != nil {
		return err
	}
	if shown != "0" {
		return errors.New("keyboard unavailable or in use")
	}
	if _, err = kb.call(ctx, "open", kbOwner+":abc:1"); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		visible, e := kb.call(ctx, "show", "")
		if e != nil || visible != "0" {
			return err
		}
		if _, e = kb.call(ctx, "open", kbOwner+":abc:0"); e != nil {
			return e
		}
	}
	kb.opened = true
	for i := 0; i < 8; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(90 * time.Millisecond):
		}
		shown, err = kb.call(ctx, "show", "")
		if err != nil {
			return err
		}
		if shown == "1" {
			if id, e := kb.call(ctx, "appID", ""); e == nil && id != "" && id != kbOwner && !strings.HasPrefix(id, kbOwner+":") {
				return errors.New("another keyboard client is active")
			}
			return nil
		}
	}
	return errors.New("keyboard did not become visible")
}
func (kb *kbSession) close() {
	if !kb.opened {
		return
	}
	kb.opened = false
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if id, e := kb.call(ctx, "appID", ""); e == nil && id != "" && id != kbOwner && !strings.HasPrefix(id, kbOwner+":") {
		return
	}
	if _, err := kb.call(ctx, "close", kbOwner); err != nil {
		log.Printf("keyboard close: %v", err)
	}
}
func topHeight(bounds string, landscape bool) int {
	var a, b, w, h int
	if n, e := fmt.Sscanf(bounds, "%d:%d:%d:%d", &a, &b, &w, &h); e == nil && n == 4 {
		if b >= 700 && b <= H-240 && w >= W/2 {
			return b
		}
		if landscape && w >= 240 && w <= H-700 && h >= W/2 {
			return H - w
		}
	}
	return 850
}

type editEvent struct{ action, text string }

func decodeKey(keys []x.Keysym, state uint16) editEvent {
	if len(keys) == 0 || state&(x.ModMaskControl|x.ModMask1|x.ModMask4) != 0 {
		return editEvent{}
	}
	if state&x.ModMask5 != 0 && len(keys) > 2 && keys[2] != 0 {
		keys = keys[2:]
	}
	sym := keys[0]
	shift := state&x.ModMaskShift != 0
	if state&x.ModMaskLock != 0 && (sym >= 'a' && sym <= 'z' || sym >= 'A' && sym <= 'Z') {
		shift = !shift
	}
	if shift {
		if len(keys) > 1 && keys[1] != 0 {
			sym = keys[1]
		} else if sym >= 'a' && sym <= 'z' {
			sym -= 32
		}
	}
	switch sym {
	case 0xff08:
		return editEvent{action: "delete"}
	case 0xffff:
		return editEvent{action: "forward"}
	case 0xff51:
		return editEvent{action: "left"}
	case 0xff53:
		return editEvent{action: "right"}
	case 0xff50:
		return editEvent{action: "home"}
	case 0xff57:
		return editEvent{action: "end"}
	case 0xff1b:
		return editEvent{action: "back"}
	case 0xff0d, 0xff8d, 0xff0a:
		return editEvent{action: "done"}
	}
	if sym >= 0xffb0 && sym <= 0xffb9 {
		sym = sym - 0xffb0 + '0'
	}
	// X11 encodes Unicode keysyms as 0x01000000 | code point. Some
	// on-screen keyboards also use the CJK code point directly.
	if sym >= 0x01000100 && sym <= 0x0110ffff {
		sym &= 0x00ffffff
	} else if sym > 255 && !(sym >= 0x3000 && sym <= 0x9fff) {
		return editEvent{}
	}
	r := rune(sym)
	if utf8.ValidRune(r) && unicode.IsPrint(r) {
		return editEvent{action: "text", text: string(r)}
	}
	return editEvent{}
}
func (d *monitor) keyEvent(ev x.KeyPressEvent) editEvent {
	if ev.Event != d.id || !d.editing.Load() {
		return editEvent{}
	}
	// Resolve the current mapping per key. The on-screen keyboard may remap
	// virtual keycodes between two consecutive Chinese characters.
	reply, err := x.GetKeyboardMapping(d.conn, ev.Detail, 1).Reply()
	if err != nil || reply == nil {
		return editEvent{}
	}
	return decodeKey(reply.Keysyms, ev.State)
}
func (d *monitor) textEvent(ev x.ClientMessageEvent) editEvent {
	if ev.Window != d.id || !d.editing.Load() || ev.Format != 8 {
		return editEvent{}
	}
	atom, err := x.GetAtomName(d.conn, ev.Type).Reply()
	if err != nil || atom == nil || atom.Name != "UTF8_STRING" {
		return editEvent{}
	}
	s := strings.TrimRight(string(ev.Data.Data8), "\x00")
	if s == "" || !utf8.ValidString(s) {
		return editEvent{}
	}
	return editEvent{action: "text", text: s}
}

type nameField struct {
	k      *keyboard
	cursor int
}

func fieldFor(k *keyboard) *nameField { return &nameField{k: k, cursor: len(k.title)} }
func (f *nameField) position(xp int) {
	k := f.k
	k.replace = false
	f.cursor = 0
	left := 341
	for _, c := range k.title {
		dx := lookupGlyph(c, 42).advance
		if xp < left+dx/2 {
			break
		}
		left += dx
		f.cursor++
	}
}
func (f *nameField) change(ev editEvent) {
	k := f.k
	if ev.action == "" || ev.action == "expose" {
		return
	}
	k.tip = ""
	switch ev.action {
	case "text":
		r := []rune(ev.text)
		for _, c := range r {
			if !unicode.IsPrint(c) || !hasGlyph(c) {
				k.tip = "这个字符暂不支持，请换一个"
				return
			}
		}
		n := len(k.title)
		if k.replace {
			n = 0
		}
		if n+len(r) > 12 {
			k.tip = "名称最多十二个字"
			return
		}
		if len(r) == 0 {
			return
		}
		if k.replace {
			k.title = nil
			f.cursor = 0
		}
		tail := append([]rune(nil), k.title[f.cursor:]...)
		k.title = append(append(k.title[:f.cursor], r...), tail...)
		f.cursor += len(r)
	case "clear":
		k.title = nil
		f.cursor = 0
	case "delete":
		if f.cursor > 0 {
			k.title = append(k.title[:f.cursor-1], k.title[f.cursor:]...)
			f.cursor--
		}
	case "forward":
		if f.cursor < len(k.title) {
			k.title = append(k.title[:f.cursor], k.title[f.cursor+1:]...)
		}
	case "home":
		f.cursor = 0
	case "end":
		f.cursor = len(k.title)
	case "left":
		f.cursor = max(0, f.cursor-1)
	case "right":
		f.cursor = min(len(k.title), f.cursor+1)
	case "done":
		k.tip = "确认名称后，点保存名称"
	default:
		return
	}
	k.replace = false
}

var fieldRect = image.Rect(320, 175, 1224, 490)

func (f *nameField) drawField(s *sheet) {
	k := f.k
	s.fill(320, 175, 904, 315, white)
	s.text(333, 211, 36, gray, "图库名称")
	s.text(1025, 211, 32, gray, fmt.Sprintf("%d / 12", len(k.title)))
	text := string(k.title)
	if k.replace {
		s.fill(330, 274, width(42, text)+24, 82, black)
		s.text(341, 315, 42, white, text)
	} else {
		s.text(341, 315, 42, black, text)
		s.fill(338+width(42, string(k.title[:f.cursor])), 282, 4, 67, black)
	}
	s.fill(333, 385, 876, 3, black)
	hint := "点名称可移动光标"
	if k.replace {
		hint = "直接输入可替换原名称"
	}
	if k.tip != "" {
		hint = k.tip
	}
	s.text(333, 447, 32, gray, hint)
}
func (f *nameField) render(thumb *image.Gray) *sheet {
	s := newSheet()
	s.back("取消")
	s.center(636, 77, 50, black, "重命名")
	s.text(1052, 77, 36, black, "重开键盘")
	s.target(button(990, 0, 270, 135, "reopen", 0))
	s.fill(52, 137, 1168, 3, black)
	if thumb != nil {
		draw.Draw(s.Gray, image.Rect(55, 188, 277, 484), scale(thumb, 222, 296, nil), image.Point{}, draw.Src)
	}
	s.box(53, 186, 226, 300, 2, gray)
	f.drawField(s)
	s.target(button(320, 252, 900, 146, "position", 0))
	s.cta(button(52, 542, 292, 115, "fallback", 0), "备用键盘", false)
	s.cta(button(370, 542, 218, 115, "clear", 0), "清空", false)
	s.cta(button(614, 542, 218, 115, "delete", 0), "退格", false)
	s.cta(button(858, 542, 362, 115, "save", 0), "保存名称", true)
	s.fill(52, 697, 1168, 2, gray)
	return s
}
