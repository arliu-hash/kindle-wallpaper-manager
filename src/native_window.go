package main

import (
	"context"
	"errors"
	"image"
	"log"
	"strings"
	"time"

	x "github.com/jezek/xgb/xproto"
)

const baseEvents = x.EventMaskButtonPress | x.EventMaskButtonRelease | x.EventMaskStructureNotify | x.EventMaskVisibilityChange

// The regular gallery draws full frames. During text entry restrict our own
// X11 window to the space above the OS keyboard. Never paint over its keys.
type editorWindow struct {
	d               *monitor
	gc              x.Gcontext
	focus           x.Window
	revert          byte
	depth, bpp, pad int
	msb             bool
	height          int
	maxBytes        int
}

func (d *monitor) openEditor() (*editorWindow, error) {
	info := x.Setup(d.conn)
	screen := info.DefaultScreen(d.conn)
	w := &editorWindow{d: d, depth: int(screen.RootDepth), height: d.screen.Height, msb: info.ImageByteOrder == x.ImageOrderMSBFirst, maxBytes: int(info.MaximumRequestLength)*4 - 64}
	for _, pf := range info.PixmapFormats {
		if pf.Depth == screen.RootDepth {
			w.bpp = int(pf.BitsPerPixel)
			w.pad = int(pf.ScanlinePad) / 8
			break
		}
	}
	if (w.bpp != 8 && w.bpp != 16 && w.bpp != 24 && w.bpp != 32) || w.pad < 1 || w.maxBytes < d.screen.Width*4 {
		return nil, errors.New("unsupported display format")
	}
	old, e := x.GetInputFocus(d.conn).Reply()
	if e != nil || old == nil {
		return nil, errors.New("no input focus")
	}
	w.focus, w.revert = old.Focus, old.RevertTo
	gc, e := x.NewGcontextId(d.conn)
	if e != nil {
		return nil, e
	}
	if e = x.CreateGCChecked(d.conn, gc, x.Drawable(d.id), 0, nil).Check(); e != nil {
		return nil, e
	}
	w.gc = gc
	for len(d.keys) > 0 {
		<-d.keys
	}
	d.editing.Store(true)
	if e = x.ChangeWindowAttributesChecked(d.conn, d.id, x.CwEventMask, []uint32{baseEvents | x.EventMaskKeyPress | x.EventMaskExposure}).Check(); e != nil {
		w.close()
		return nil, e
	}
	if e = x.SetInputFocusChecked(d.conn, x.InputFocusParent, d.id, x.TimeCurrentTime).Check(); e != nil {
		w.close()
		return nil, e
	}
	return w, nil
}
func (w *editorWindow) resize(h int) error {
	d := w.d
	params := []uint32{0, 0, uint32(d.screen.Width), uint32(h)}
	if d.screen.rotated {
		params = []uint32{uint32(d.screen.Height - h), 0, uint32(h), uint32(d.screen.Width)}
	}
	if e := x.ConfigureWindowChecked(d.conn, d.id, x.ConfigWindowX|x.ConfigWindowY|x.ConfigWindowWidth|x.ConfigWindowHeight, params).Check(); e != nil {
		return e
	}
	w.height = h
	return nil
}
func (w *editorWindow) close() {
	d := w.d
	d.editing.Store(false)
	_ = x.ChangeWindowAttributesChecked(d.conn, d.id, x.CwEventMask, []uint32{baseEvents}).Check()
	if w.height != d.screen.Height {
		_ = w.resize(d.screen.Height)
	}
	if now, err := x.GetInputFocus(d.conn).Reply(); err == nil && now != nil && now.Focus == d.id {
		_ = x.SetInputFocusChecked(d.conn, w.revert, w.focus, x.TimeCurrentTime).Check()
	}
	x.FreeGC(d.conn, w.gc)
}
func (w *editorWindow) encode(src *image.Gray, r image.Rectangle) (image.Rectangle, int, []byte) {
	src = w.d.screen.raster(src, r, w.height)
	r = src.Bounds()
	out := r
	if w.d.screen.rotated {
		out = image.Rect(w.height-r.Max.Y, r.Min.X, w.height-r.Min.Y, r.Max.X)
	}
	step := w.bpp / 8
	stride := (out.Dx()*step + w.pad - 1) / w.pad * w.pad
	data := make([]byte, stride*out.Dy())
	for row := 0; row < out.Dy(); row++ {
		for col := 0; col < out.Dx(); col++ {
			sx, sy := r.Min.X+col, r.Min.Y+row
			if w.d.screen.rotated {
				sx, sy = r.Min.X+row, r.Max.Y-1-col
			}
			g := src.GrayAt(sx, sy).Y
			pos := row*stride + col*step
			switch step {
			case 1:
				data[pos] = g
			case 2:
				px := uint16(g>>3)<<11 | uint16(g>>2)<<5 | uint16(g>>3)
				if w.depth == 15 {
					px = uint16(g>>3) * 1057
				}
				data[pos], data[pos+1] = byte(px), byte(px>>8)
				if w.msb {
					data[pos], data[pos+1] = data[pos+1], data[pos]
				}
			default:
				data[pos], data[pos+1], data[pos+2] = g, g, g
				if step == 4 {
					data[pos+3] = 255
					if w.msb {
						data[pos], data[pos+3] = 255, g
					}
				}
			}
		}
	}
	return out, stride, data
}
func (w *editorWindow) paint(s *sheet, r image.Rectangle) error {
	out, stride, data := w.encode(s.Gray, r)
	if stride < 1 || w.maxBytes < stride {
		return errors.New("unsupported scanline")
	}
	rows := min(128*1024, w.maxBytes) / stride
	var writes []x.PutImageCookie
	for y := 0; y < out.Dy(); y += rows {
		n := min(rows, out.Dy()-y)
		req := x.PutImageChecked(w.d.conn, x.ImageFormatZPixmap, x.Drawable(w.d.id), w.gc, uint16(out.Dx()), uint16(n), int16(out.Min.X), int16(out.Min.Y+y), 0, byte(w.depth), data[y*stride:(y+n)*stride])
		writes = append(writes, req)
	}
	w.d.conn.Sync()
	for _, req := range writes {
		if e := req.Check(); e != nil {
			return e
		}
	}
	return nil
}

func (d *monitor) nativeRename(ctx context.Context, m *model, call kbCall) error {
	k := m.keyboard
	field := fieldFor(k)
	s := field.render(m.thumbnail(m.selected))
	w, err := d.openEditor()
	if err != nil {
		return err
	}
	defer w.close()
	kb := kbSession{call: call}
	defer kb.close()
	for ctx.Err() == nil {
		if err = kb.start(ctx); err != nil {
			return err
		}
		bounds, _ := kb.call(ctx, "bounds", "")
		height, e := d.screen.panelHeight(bounds)
		if e != nil {
			return e
		}
		if err = w.resize(height); err != nil {
			return err
		}
		if err = w.paint(s, s.Bounds()); err != nil {
			return err
		}
		log.Printf("system keyboard opened, panel %d", w.height)
		err = d.editLoop(ctx, m, field, s, w.paint)
		if err != errReopen {
			return err
		}
		kb.close()
		field.drawField(s)
	}
	return ctx.Err()
}

var errReopen = errors.New("reopen")

// Use a single consumer for committed keys and taps. Coalesce only repaints,
// never text. A tap on Save/Cancel remains an explicit action.
func (d *monitor) editLoop(ctx context.Context, m *model, f *nameField, s *sheet, paint func(*sheet, image.Rectangle) error) error {
	ready := time.Now()
	idle := time.NewTimer(idleTimeout)
	defer idle.Stop()
	var down hit
	var downX, downY int
	var refresh <-chan time.Time
	redrawAll := false
	for {
		var ev editEvent
		switchAction := false
		select {
		case <-ctx.Done():
			m.keyboard = nil
			return nil
		case <-idle.C:
			m.keyboard = nil
			return nil
		case <-refresh:
			f.drawField(s)
			rect := fieldRect
			if redrawAll {
				rect = s.Bounds()
			}
			if err := paint(s, rect); err != nil {
				return err
			}
			redrawAll = false
			refresh = nil
			continue
		case ev = <-d.keys:
			if ev.action == "expose" {
				redrawAll = true
			}
		case p := <-d.input:
			if p.sent.Before(ready) {
				continue
			}
			b := s.lookup(p.x, p.y)
			if p.down {
				down = b
				downX, downY = p.x, p.y
				continue
			}
			if b.action == "" || down != b || abs(p.x-downX) >= 75 || abs(p.y-downY) >= 75 {
				down = hit{}
				continue
			}
			down = hit{}
			if b.action == "position" {
				f.position(p.x)
				f.k.tip = ""
			} else {
				ev.action = b.action
			}
			switchAction = true
		}
		if ev.action != "expose" {
			idle.Reset(idleTimeout)
		}
		switch ev.action {
		case "back":
			m.keyboard = nil
			return nil
		case "reopen":
			return errReopen
		case "fallback":
			f.k.tip = ""
			return nil
		case "save":
			if !switchAction {
				continue
			}
			if strings.TrimSpace(string(f.k.title)) == "" {
				f.k.tip = "名称不能为空"
			} else {
				m.tap(hit{action: "save"})
				return nil
			}
		default:
			f.change(ev)
		}
		if refresh == nil {
			refresh = time.After(28 * time.Millisecond)
		}
	}
}
