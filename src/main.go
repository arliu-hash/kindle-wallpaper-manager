package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/jezek/xgb"
	x "github.com/jezek/xgb/xproto"
	"image/png"
	"log"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	root     = "/mnt/us"
	plugin   = root + "/extensions/custom-screensaver"
	modePath = "/tmp/custom_ss_mode"
	pidPath  = "/tmp/custom_ss_daemon.pid"
)

func read(path string) string { b, _ := os.ReadFile(path); return strings.TrimSpace(string(b)) }
func active() bool {
	pid, err := strconv.Atoi(read(pidPath))
	if err != nil || pid <= 1 {
		return false
	}
	return strings.Contains(read(fmt.Sprintf("/proc/%d/cmdline", pid)), plugin+"/custom_ss_daemon.sh")
}
func toggle(arg string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 18*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", plugin+"/toggle.sh", arg)
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
func enable(mode string) error {
	wasRunning := active()
	if !wasRunning {
		if e := toggle("toggle"); e != nil {
			return e
		}
		if !active() {
			return errors.New("screensaver did not start")
		}
	}
	value := "shuffle"
	if mode == "sequence" {
		value = "sequential"
	}
	before := read(modePath)
	if e := atomicWrite(modePath, []byte(value+"\n")); e != nil {
		if !wasRunning {
			_ = disable()
		}
		return e
	}
	if e := atomicWrite("/tmp/custom_ss_last", []byte("-1\n")); e != nil {
		if !wasRunning {
			_ = disable()
		} else {
			_ = atomicWrite(modePath, []byte(before+"\n"))
		}
		return e
	}
	return nil
}
func disable() error {
	if !active() {
		return nil
	}
	if e := toggle("disable"); e != nil {
		return e
	}
	if active() {
		return errors.New("screensaver still active")
	}
	return nil
}

type pointer struct {
	x, y int
	down bool
	sent time.Time
}
type monitor struct {
	conn    *xgb.Conn
	id      x.Window
	input   chan pointer
	screen  display
	editing atomic.Bool
	keys    chan editEvent
}

func connect() (*monitor, error) {
	conn, e := xgb.NewConnDisplay(":0")
	if e != nil {
		// Also support a local X server using only a Linux abstract socket.
		socket, err := net.DialTimeout("unix", "@/tmp/.X11-unix/X0", 2*time.Second)
		if err != nil {
			return nil, e
		}
		conn, err = xgb.NewConnNet(socket)
		if err != nil {
			socket.Close()
			return nil, err
		}
	}
	m, e := attach(conn)
	if e != nil {
		conn.Close()
	}
	return m, e
}
func attach(conn *xgb.Conn) (*monitor, error) {
	screen := x.Setup(conn).DefaultScreen(conn)
	ww, hh := int(screen.WidthInPixels), int(screen.HeightInPixels)
	view, e := newDisplay(ww, hh)
	if e != nil {
		return nil, e
	}
	win, e := x.NewWindowId(conn)
	if e != nil {
		return nil, e
	}
	// The stock X server dispatches taps to this window. FBInk paints the screen,
	// so no backing pixmap, raw input grab, or stopped framework is needed.
	flags := uint32(x.CwBackPixmap | x.CwOverrideRedirect | x.CwEventMask)
	events := uint32(baseEvents)
	e = x.CreateWindowChecked(conn, 0, win, screen.Root, 0, 0, uint16(ww), uint16(hh), 0, x.WindowClassInputOutput, 0, flags, []uint32{0, 1, events}).Check()
	if e != nil {
		return nil, e
	}
	title := []byte("Wallpaper Manager")
	x.ChangeProperty(conn, x.PropModeReplace, win, x.AtomWmName, x.AtomString, 8, uint32(len(title)), title)
	if e = x.MapWindowChecked(conn, win).Check(); e != nil {
		return nil, e
	}
	m := &monitor{conn: conn, id: win, input: make(chan pointer, 64), screen: view, keys: make(chan editEvent, 128)}
	log.Printf("window %dx%d mapped, portrait %dx%d, UI %v", ww, hh, view.Width, view.Height, view.content)
	return m, nil
}
func (m *monitor) events(ctx context.Context, stop context.CancelFunc) {
	defer stop()
	for {
		ev, e := m.conn.WaitForEvent()
		if e != nil {
			log.Println(e)
			return
		}
		if ev == nil {
			return
		}
		var key editEvent
		switch v := ev.(type) {
		case x.KeyPressEvent:
			key = m.keyEvent(v)
		case x.ClientMessageEvent:
			key = m.textEvent(v)
		case x.ExposeEvent:
			if v.Window == m.id && v.Count == 0 && m.editing.Load() {
				key.action = "expose"
			}
		}
		if key.action != "" {
			select {
			case m.keys <- key:
			case <-ctx.Done():
				return
			}
			continue
		}
		var b x.ButtonPressEvent
		down := false
		switch v := ev.(type) {
		case x.ButtonPressEvent:
			b = v
			down = true
		case x.ButtonReleaseEvent:
			b = x.ButtonPressEvent(v)
		case x.VisibilityNotifyEvent:
			if v.State == x.VisibilityFullyObscured {
				return
			}
			continue
		case x.UnmapNotifyEvent, x.DestroyNotifyEvent:
			return
		case x.ConfigureNotifyEvent:
			// A keyboard resize changes only the long axis. Never use stale
			// touch mapping after the device switches orientation.
			if v.Window == m.id && (m.screen.rotated && int(v.Height) != m.screen.Width || !m.screen.rotated && int(v.Width) != m.screen.Width) {
				return
			}
			continue
		default:
			continue
		}
		if b.Event != m.id || b.Detail != 1 {
			continue
		}
		u, v := m.screen.point(int(b.EventX), int(b.EventY))
		if m.editing.Load() {
			u, v = m.screen.point(int(b.RootX), int(b.RootY))
		}
		select {
		case m.input <- pointer{u, v, down, time.Now()}:
		case <-ctx.Done():
			return
		}
	}
}
func (m *monitor) close() {
	x.DestroyWindowChecked(m.conn, m.id).Check()
	m.conn.Close()
}
func wakeRefresh() {
	ctx, end := context.WithTimeout(context.Background(), 2*time.Second)
	defer end()
	state, _ := exec.CommandContext(ctx, "lipc-get-prop", "com.lab126.powerd", "state").Output()
	if len(state) == 0 || strings.EqualFold(strings.TrimSpace(string(state)), "active") {
		_ = exec.CommandContext(ctx, "xrefresh").Run()
	}
}
func (d display) show(ctx context.Context, dir string, s *sheet) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	path := filepath.Join(dir, "page.png")
	f, e := os.Create(path)
	if e != nil {
		return e
	}
	enc := png.Encoder{CompressionLevel: png.NoCompression}
	e = enc.Encode(f, d.raster(s.Gray, s.Bounds(), d.Height))
	if ce := f.Close(); e == nil {
		e = ce
	}
	if e != nil {
		return e
	}
	child, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	cmd := exec.CommandContext(child, plugin+"/bin/screensaver_draw", path)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("display: %w %.200s", err, out)
	}
	return nil
}
func awaitTap(ctx context.Context, events <-chan pointer, s *sheet, ready time.Time) (hit, bool) {
	timer := time.NewTimer(idleTimeout)
	defer timer.Stop()
	var first hit
	var px, py int
	for {
		select {
		case <-ctx.Done():
			return hit{}, false
		case <-timer.C:
			return hit{}, false
		case p, ok := <-events:
			if !ok {
				return hit{}, false
			}
			if p.sent.Before(ready) {
				continue
			}
			if p.down {
				first = s.lookup(p.x, p.y)
				px, py = p.x, p.y
				continue
			}
			if first.action != "" && first == s.lookup(p.x, p.y) && abs(px-p.x) < 75 && abs(py-p.y) < 75 {
				return first, true
			}
			first = hit{}
		}
	}
}
func run() error {
	if err := checkRuntime(read("/etc/prettyversion.txt"), plugin); err != nil {
		return err
	}
	lock, err := os.OpenFile("/tmp/pw6-gallery.lock", os.O_RDWR|os.O_CREATE, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = lockGallery(lock); err != nil {
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil
		}
		return err
	}
	dir, err := os.MkdirTemp("/tmp", "pw6-gallery-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	lib, err := openLibrary(root)
	if err != nil {
		return err
	}
	id, label := lib.current(active(), read(modePath))
	model := newModel(lib, id, label)
	log.Printf("library count %d, current %s", len(lib.items), label)
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP)
	defer cancel()
	sleeper := exec.CommandContext(ctx, "lipc-wait-event", "com.lab126.powerd", "goingToScreenSaver")
	if err := sleeper.Start(); err == nil {
		go func() {
			if sleeper.Wait() == nil {
				cancel()
			}
		}()
	}
	d, err := connect()
	if err != nil {
		return err
	}
	defer wakeRefresh()
	defer d.close()
	go d.events(ctx, cancel)
	var repeatAfter time.Time
	for ctx.Err() == nil {
		screen := model.render()
		if err := d.screen.show(ctx, dir, screen); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		ready := time.Now()
		if !repeatAfter.IsZero() && model.keyboard != nil && model.dialog == "" {
			ready = repeatAfter
		}
		repeatAfter = time.Time{}
		button, ok := awaitTap(ctx, d.input, screen, ready)
		if !ok {
			return nil
		}
		if model.keyboard == nil {
			log.Printf("action %s", button.action)
		} else if button.action == "char" || button.action == "delete" {
			repeatAfter = time.Now()
		}
		key := model.tap(button)
		if (button.action == "rename" || button.action == "native") && model.keyboard != nil {
			model.keyboard.compose = ""
			model.keyboard.tip = ""
			if e := d.nativeRename(ctx, model, lipcKeyboard); e != nil && ctx.Err() == nil {
				log.Printf("native keyboard unavailable: %v", e)
				if model.keyboard != nil {
					model.keyboard.tip = "系统键盘不可用，已切到备用键盘"
				}
			}
			continue
		}
		if key == "exit" {
			return nil
		}
		if key == "" {
			continue
		}
		if ctx.Err() != nil {
			return nil
		}
		if key == "shuffle" || key == "sequence" || key == "remove" || key == "bring" {
			preparing := newSheet()
			title := "正在准备轮换"
			if key == "remove" || key == "bring" {
				title = "正在更新图库"
			}
			preparing.center(636, 791, 50, black, title)
			preparing.center(636, 900, 36, gray, "请稍候")
			if e := d.screen.show(ctx, dir, preparing); e != nil {
				if ctx.Err() != nil {
					return nil
				}
				return e
			}
		}
		start := func(mode string) error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return enable(mode)
		}
		switch key {
		case "bring", "remove":
			if err = model.edit(key, start); err != nil {
				model.failure(err)
			} else {
				model.current, model.label = lib.current(active(), read(modePath))
			}
			continue
		case "sequence", "shuffle":
			err = lib.play(model.picks, key, start)
		default:
			err = lib.apply(key, func() error { return start("single") }, disable)
		}
		if err != nil {
			model.failure(err)
			continue
		}
		log.Printf("selection confirmed: %s", key)
		if ctx.Err() != nil {
			return nil
		}
		title, caption := "已设为锁屏", "下次锁屏时显示"
		if key == "shuffle" {
			title = "已开启随机轮换"
			caption = "每次锁屏随机显示一张"
		}
		if key == "sequence" {
			title = "已开启顺序循环"
			caption = "每次锁屏按顺序换一张"
		}
		if key == "restore" {
			title = "已恢复原图"
			caption = "默认壁纸"
		}
		if key == "stock" {
			title = "已恢复系统锁屏"
			caption = "壁纸库已保留"
		}
		if e := d.screen.show(ctx, dir, message(title, caption)); e != nil {
			if ctx.Err() != nil {
				return nil
			}
			return e
		}
		select {
		case <-ctx.Done():
		case <-time.After(1450 * time.Millisecond):
		}
		return nil
	}
	return nil
}
func main() {
	if e := run(); e != nil {
		log.Println(e)
		os.Exit(1)
	}
}
