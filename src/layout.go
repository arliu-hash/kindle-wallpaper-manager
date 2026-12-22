package main

import (
	"bytes"
	"compress/zlib"
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"io"
	"log"
	"math"
	"slices"
)

const W, H = 1272, 1696
const black, white, gray = 0, 255, 83

//go:embed labels.dat
var packed []byte

type glyph struct {
	advance, x, y int
	mask          *image.Alpha
}

var glyphs = map[int]glyph{}

//go:embed han.dat
var han []byte

func init() { unpack(han); unpack(packed) }
func unpack(packed []byte) {
	r, err := zlib.NewReader(bytes.NewReader(packed))
	if err != nil {
		panic(err)
	}
	data, err := io.ReadAll(r)
	r.Close()
	if err != nil {
		panic(err)
	}
	for len(data) > 0 {
		k := int(binary.LittleEndian.Uint32(data))<<8 | int(data[4])
		w, h := int(data[6]), int(data[7])
		glyphs[k] = glyph{int(data[5]), int(int8(data[8])), int(int8(data[9])), &image.Alpha{Pix: data[10 : 10+w*h], Stride: w, Rect: image.Rect(0, 0, w, h)}}
		data = data[10+w*h:]
	}
}

type sheet struct {
	*image.Gray
	targets []hit
}
type hit struct {
	box    image.Rectangle
	action string
	index  int
}

func button(x, y, w, h int, key string, index int) hit {
	return hit{image.Rect(x, y, x+w, y+h), key, index}
}
func (s *sheet) target(b hit) { s.targets = append(s.targets, b) }
func (s *sheet) lookup(x, y int) hit {
	for _, b := range s.targets {
		if image.Pt(x, y).In(b.box) {
			return b
		}
	}
	return hit{}
}
func ink(v uint8) *image.Uniform { return image.NewUniform(color.Gray{v}) }
func (s *sheet) fill(x, y, w, h int, v uint8) {
	draw.Draw(s.Gray, image.Rect(x, y, x+w, y+h), ink(v), image.Point{}, draw.Src)
}
func (s *sheet) box(x, y, w, h, t int, v uint8) {
	s.fill(x, y, w, t, v)
	s.fill(x, y+h-t, w, t, v)
	s.fill(x, y, t, h, v)
	s.fill(x+w-t, y, t, h, v)
}
func (s *sheet) circle(x, y, r int, v uint8) {
	for j := -r; j <= r; j++ {
		n := int(math.Sqrt(float64(r*r - j*j)))
		s.fill(x-n, y+j, 2*n+1, 1, v)
	}
}
func (s *sheet) line(x1, y1, x2, y2, r int, v uint8) {
	n := max(abs(x2-x1), abs(y2-y1), 1)
	for k := 0; k <= n; k++ {
		s.circle(x1+(x2-x1)*k/n, y1+(y2-y1)*k/n, r, v)
	}
}
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
func hasGlyph(c rune) bool { _, ok := glyphs[int(c)<<8|36]; return ok }
func lookupGlyph(c rune, sz int) glyph {
	if g, ok := glyphs[int(c)<<8|sz]; ok {
		return g
	}
	if g, ok := glyphs[int(c)<<8|36]; ok {
		return g
	}
	return glyphs[int('?')<<8|36]
}
func shorten(s string, sz, limit int) string {
	if width(sz, s) <= limit {
		return s
	}
	n := width(sz, "…")
	for i, c := range s {
		n += lookupGlyph(c, sz).advance
		if n > limit {
			return s[:i] + "…"
		}
	}
	return s
}
func (s *sheet) text(x, y, sz int, v uint8, msg string) {
	for _, c := range msg {
		g := lookupGlyph(c, sz)
		ox, oy := x+g.x, y+g.y
		draw.DrawMask(s.Gray, g.mask.Bounds().Add(image.Pt(ox, oy)), ink(v), image.Point{}, g.mask, image.Point{}, draw.Over)
		x += g.advance
	}
}
func width(sz int, msg string) int {
	n := 0
	for _, c := range msg {
		n += lookupGlyph(c, sz).advance
	}
	return n
}
func (s *sheet) center(x, y, sz int, v uint8, msg string) { s.text(x-width(sz, msg)/2, y, sz, v, msg) }
func (s *sheet) arrow(x, y, dir int, v uint8) {
	s.line(x-9*dir, y-17, x+8*dir, y, 3, v)
	s.line(x-9*dir, y+17, x+8*dir, y, 3, v)
}
func (s *sheet) tick(x, y int, v uint8) {
	s.line(x-11, y, x-3, y+9, 3, v)
	s.line(x-3, y+9, x+13, y-10, 3, v)
}
func (s *sheet) cta(b hit, label string, inverse bool) {
	r := b.box
	c := r.Min.Add(r.Max).Div(2)
	fg := uint8(black)
	if inverse {
		s.fill(r.Min.X, r.Min.Y, r.Dx(), r.Dy(), black)
		fg = white
	} else {
		s.box(r.Min.X, r.Min.Y, r.Dx(), r.Dy(), 3, black)
	}
	s.center(c.X, c.Y, 36, fg, label)
	s.target(b)
}
func newSheet() *sheet {
	s := &sheet{Gray: image.NewGray(image.Rect(0, 0, W, H))}
	s.fill(0, 0, W, H, white)
	return s
}

// Composite against a white page before sampling to make transparent black ink visible.
// A two-by-two footprint preserves fine stipple and improves downscaled previews.
func scale(src image.Image, w, h int, paper *image.Gray) *image.Gray {
	dst := image.NewGray(image.Rect(0, 0, w, h))
	b := src.Bounds()
	if paper != nil {
		draw.Draw(dst, dst.Bounds(), paper, image.Point{}, draw.Src)
	} else {
		draw.Draw(dst, dst.Bounds(), ink(white), image.Point{}, draw.Src)
	}
	if b.Dx() == w && b.Dy() == h {
		draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Over)
		return dst
	}
	n := 1
	if b.Dx() > w*2 {
		n = 2
	}
	cols := make([]int, w*n)
	rows := make([]int, h*n)
	for i := range cols {
		cols[i] = (2*i+1)*b.Dx()/(2*w*n) + b.Min.X
	}
	for i := range rows {
		rows[i] = (2*i+1)*b.Dy()/(2*h*n) + b.Min.Y
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			bg := int(dst.Pix[y*w+x])
			total := 0
			for v := 0; v < n; v++ {
				for u := 0; u < n; u++ {
					a, c := cols[x*n+u], rows[y*n+v]
					switch im := src.(type) {
					case *image.NRGBA:
						p := im.NRGBAAt(a, c)
						gray := (int(p.R)*77 + int(p.G)*150 + int(p.B)*29) >> 8
						total += (gray*int(p.A) + bg*(255-int(p.A)) + 127) / 255
					case *image.Gray:
						total += int(im.GrayAt(a, c).Y)
					default:
						r, g, bl, alpha := src.At(a, c).RGBA()
						total += int((r*77+g*150+bl*29)>>16) + bg*(65535-int(alpha))/65535
					}
				}
			}
			dst.Pix[y*w+x] = uint8(min(255, total/(n*n)))
		}
	}
	return dst
}
func paper() *image.Gray {
	page := newSheet()
	poem := []rune("春江潮水连海平，海上明月共潮生。滟滟随波千万里，何处春江无月明。江流宛转绕芳甸，月照花林皆似霰。空里流霜不觉飞，汀上白沙看不见。江天一色无纤尘，皎皎空中孤月轮。江畔何人初见月，江月何年初照人。人生代代无穷已，江月年年望相似。不知江月待何人，但见长江送流水。白云一片去悠悠，青枫浦上不胜愁。谁家今夜扁舟子，何处相思明月楼。可怜楼上月徘徊，应照离人妆镜台。玉户帘中卷不去，捣衣砧上拂还来。此时相望不相闻，愿逐月华流照君。鸿雁长飞光不度，鱼龙潜跃水成文。昨夜闲潭梦落花，可怜春半不还家。江水流春去欲尽，江潭落月复西斜。斜月沉沉藏海雾，碣石潇湘无限路。不知乘月几人归，落月摇情满江树。")
	for i := 0; i < 24; i++ {
		start := i * 32 % len(poem)
		page.center(468, 50+50*i, 27, black, string(append(poem, poem...)[start:start+32]))
	}
	return page.Gray
}

type model struct {
	lib                          *library
	page, selected, savedPage    int
	current, label, dialog, view string
	book                         bool
	thumbs                       map[string]*image.Gray
	preview                      image.Image
	external                     []picture
	picks                        []string
	keyboard                     *keyboard
	notice                       string
}

func newModel(l *library, current, label string) *model {
	return &model{lib: l, current: current, label: label, selected: -1, thumbs: make(map[string]*image.Gray)}
}
func (m *model) items() []picture {
	if m.view == "trash" || m.view == "import" {
		return m.external
	}
	return m.lib.items
}
func (m *model) pages() int { return max(1, (len(m.items())+5)/6) }
func (m *model) thumbnail(i int) *image.Gray {
	p := &m.items()[i]
	if t := m.thumbs[p.path]; t != nil {
		return t
	}
	raw, e := readImage(p.path)
	if e != nil {
		p.bad = true
		return nil
	}
	thumb := scale(raw, 360, 480, nil)
	if len(m.thumbs) >= 24 {
		m.thumbs = map[string]*image.Gray{}
	}
	m.thumbs[p.path] = thumb
	return thumb
}
func (s *sheet) back(text string) {
	s.arrow(74, 78, -1, black)
	s.text(105, 77, 36, black, text)
	s.target(button(0, 0, 238, 137, "back", 0))
}
func (s *sheet) footer(labels, actions []string, primary int) {
	n := len(labels)
	dx := 1200 / n
	for i, txt := range labels {
		s.cta(button(52+i*dx, 1528, dx-32, 116, actions[i], 0), txt, i == primary)
	}
}
func (m *model) gallery() *sheet {
	s := newSheet()
	items := m.items()
	if m.view == "" {
		s.box(53, 50, 65, 55, 4, black)
		s.circle(98, 66, 6, black)
		s.line(57, 92, 76, 72, 2, black)
		s.line(76, 72, 101, 101, 2, black)
		s.line(93, 92, 103, 83, 2, black)
		s.line(103, 83, 115, 94, 2, black)
		s.text(139, 74, 60, black, "壁纸管理")
		s.text(405, 82, 32, gray, fmt.Sprintf("%d 张", len(items)))
		s.text(600, 78, 32, gray, "当前")
		s.text(686, 78, 32, black, shorten(m.label, 32, 360))
		s.line(1101, 64, 1129, 92, 2, black)
		s.line(1101, 92, 1129, 64, 2, black)
		s.text(1151, 77, 36, black, "退出")
		s.target(button(1064, 10, 208, 128, "exit", 0))
	} else {
		s.back("返回")
		title := map[string]string{"rotate": "选择轮换", "manage": "管理壁纸", "trash": "回收站", "import": "添加壁纸"}[m.view]
		s.center(636, 76, 50, black, title)
		sub := fmt.Sprintf("共 %d 张", len(items))
		if m.view == "rotate" {
			sub = fmt.Sprintf("已选 %d 张", len(m.picks))
		}
		s.center(1080, 78, 36, black, sub)
	}
	s.fill(52, 137, 1168, 3, black)
	for pos := 0; pos < 6; pos++ {
		i := m.page*6 + pos
		if i >= len(items) {
			break
		}
		x, y := 52+404*(pos%3), 184+576*(pos/3)
		thumb := m.thumbnail(i)
		p := items[i]
		if thumb != nil {
			draw.Draw(s.Gray, image.Rect(x, y, x+360, y+480), thumb, image.Point{}, draw.Src)
		} else {
			s.center(x+180, y+240, 32, gray, "图片无法读取")
		}
		s.box(x-1, y-1, 362, 482, 2, 112)
		checked := m.current == p.name && (m.view == "" || m.view == "manage")
		if m.view == "rotate" {
			n := slices.Index(m.picks, p.name)
			checked = n >= 0
			s.circle(x+43, y+43, 37, white)
			s.circle(x+43, y+43, 32, black)
			if checked {
				s.center(x+43, y+43, 32, white, fmt.Sprint(n+1))
			} else {
				s.circle(x+43, y+43, 28, white)
			}
		}
		if checked {
			s.box(x-9, y-9, 378, 498, 5, black)
		}
		if checked && m.view != "rotate" {
			t := shorten(p.title, 36, 296)
			cx := x + 180 - width(36, t)/2 - 12
			s.circle(cx, y+526, 18, black)
			s.tick(cx, y+526, white)
			s.center(x+204, y+526, 36, black, t)
		} else {
			s.center(x+180, y+524, 36, black, shorten(p.title, 36, 360))
		}
		s.target(button(x-13, y-14, 386, 573, "view", i))
	}
	if len(items) == 0 {
		a, b := "壁纸库为空", "点管理壁纸，添加新图片"
		if m.view == "import" {
			a, b = "没有可添加的新图片", "请先将图片复制到设备的 Pictures 目录"
		}
		if m.view == "trash" {
			a, b = "回收站为空", "移除的图片可在这里找回"
		}
		if m.view == "manage" {
			b = "点下方的添加壁纸"
		}
		s.center(W/2, 680, 42, black, a)
		s.center(W/2, 770, 32, gray, b)
	}
	for _, dir := range []int{-1, 1} {
		enabled := m.page+dir >= 0 && m.page+dir < m.pages()
		col := uint8(165)
		if enabled {
			col = black
		}
		x := 636 + dir*427
		txt := "上一页"
		if dir > 0 {
			txt = "下一页"
		}
		s.arrow(x+dir*87, 1399, dir, col)
		s.center(x, 1399, 36, col, txt)
		if enabled {
			s.target(button(x-148, 1339, 296, 126, "page", dir))
		}
	}
	hint := map[string]string{"rotate": "按点选顺序编号，再点可取消", "manage": "点图片可改名或移除", "import": "点图片预览，再添加到图库", "trash": "点图片可恢复到图库"}[m.view]
	if m.notice != "" {
		hint = m.notice
	}
	cy := 1402
	if hint != "" {
		cy = 1376
		s.center(636, 1440, 32, gray, hint)
	}
	s.center(636, cy, 36, black, fmt.Sprintf("%d  /  %d", m.page+1, m.pages()))
	s.fill(52, 1480, 1168, 2, black)
	switch m.view {
	case "rotate":
		s.footer([]string{"全选", "清空", "顺序循环", "随机播放"}, []string{"all", "none", "sequence", "shuffle"}, map[bool]int{true: 3, false: 2}[m.lib.state.Mode == "shuffle" || m.current == "shuffle"])
	case "manage":
		s.footer([]string{"添加壁纸", "回收站", "完成"}, []string{"import", "trash", "back"}, 0)
	case "trash", "import":
		s.footer([]string{"返回管理壁纸"}, []string{"back"}, -1)
	default:
		s.footer([]string{"选择轮换", "管理壁纸", "恢复原图", "系统锁屏"}, []string{"rotate", "manage", "restore", "stock"}, 0)
	}
	return s
}
func (m *model) detail() *sheet {
	s := newSheet()
	s.back("返回")
	p := m.items()[m.selected]
	s.center(636, 77, 42, black, shorten(p.title, 42, 690))
	txt := "书页效果"
	if m.book {
		txt = "白底预览"
	}
	s.text(1076, 77, 36, black, txt)
	s.target(button(996, 0, 276, 142, "paper", 0))
	s.fill(52, 137, 1168, 3, black)
	if m.preview != nil {
		var bg *image.Gray
		if m.book {
			bg = paper()
		}
		out := scale(m.preview, 936, 1248, bg)
		draw.Draw(s.Gray, image.Rect(168, 185, 1104, 1433), out, image.Point{}, draw.Src)
	} else {
		s.center(636, 812, 42, gray, "图片无法读取")
	}
	s.box(166, 183, 940, 1252, 2, gray)
	for _, dir := range []int{-1, 1} {
		if len(m.items()) < 2 {
			break
		}
		x := 636 + dir*554
		s.arrow(x, 810, dir, black)
		s.target(button(x-82, 174, 164, 1270, "step", dir))
	}
	switch m.view {
	case "import":
		s.footer([]string{"添加到图库"}, []string{"bring"}, 0)
	case "trash":
		s.footer([]string{"恢复到图库"}, []string{"bring"}, 0)
	default:
		s.footer([]string{"重命名", "设为锁屏", "移除"}, []string{"rename", "apply", "remove"}, 1)
	}
	return s
}
func (m *model) render() *sheet {
	var s *sheet
	if m.keyboard != nil {
		s = m.keyboard.render(m.items()[m.selected], m.thumbnail(m.selected))
	} else if m.selected >= 0 {
		s = m.detail()
	} else {
		s = m.gallery()
	}
	if m.dialog == "" {
		return s
	}
	s.targets = nil
	for i, v := range s.Pix {
		s.Pix[i] = (v >> 1) + 42
	}
	s.fill(123, 605, 1036, 486, white)
	s.box(123, 605, 1036, 486, 5, black)
	s.fill(113, 595, 1036, 486, white)
	s.box(113, 595, 1036, 486, 5, black)
	var title, sub string
	confirm := "确认"
	switch m.dialog {
	case "shuffle":
		title = "随机播放"
		sub = fmt.Sprintf("每次锁屏从选中的 %d 张中随机显示一张", len(m.picks))
	case "sequence":
		title = "顺序循环"
		sub = fmt.Sprintf("按点选顺序循环 %d 张，每次锁屏换一张", len(m.picks))
	case "restore":
		title = "恢复原图"
		sub = "锁屏将换回「默认壁纸」"
	case "stock":
		title = "系统锁屏"
		sub = "停用自定义屏保，保留所有壁纸"
	case "remove":
		title = "移到回收站"
		sub = "同时移出轮换，以后可在回收站恢复"
		confirm = "移除"
	default:
		confirm = ""
		switch m.dialog {
		case "bad":
			title = "图片无法读取"
			sub = "请换一张图片试试"
		case "few":
			title = "请至少选两张"
			sub = "点缩略图选择壁纸，再点一次取消"
		case "inuse":
			title = "正在用作锁屏"
			sub = "请先换一张锁屏，或切回系统锁屏"
		case "changed":
			title = "锁屏目录有其他图片"
			sub = "请先在图库中重新选择锁屏"
		case "duplicate":
			title = "图库里已有这张图片"
			sub = "保留现有图片，没有重复添加"
		case "nooriginal":
			title = "原图不在图库"
			sub = "请从回收站恢复，或重新添加原图"
		case "invalid":
			title = "请输入新名称"
			sub = "名称限一至十二个字"
		default:
			title = "未能完成操作"
			sub = "请检查剩余空间、图片和屏保插件"
		}
	}
	s.center(631, 698, 50, black, title)
	s.center(631, 807, 36, black, sub)
	if confirm == "" {
		s.cta(button(310, 905, 642, 111, "cancel", 0), "返回", false)
	} else {
		s.cta(button(174, 905, 437, 111, "cancel", 0), "取消", false)
		s.cta(button(651, 905, 437, 111, "confirm", 0), confirm, true)
	}
	return s
}
func (m *model) open(i int) {
	if i < 0 || i >= len(m.items()) {
		return
	}
	raw, err := readImage(m.items()[i].path)
	if err != nil && m.view != "manage" && m.view != "trash" {
		m.dialog = "bad"
		return
	}
	m.preview = raw
	m.selected = i
	m.page = i / 6
}
func (m *model) tap(b hit) string {
	m.notice = ""
	if m.keyboard != nil && m.dialog == "" {
		switch b.action {
		case "back":
			m.keyboard = nil
		case "save":
			k := m.keyboard
			if k.compose != "" {
				k.tip = "请先选字或退格"
				return ""
			}
			p := m.items()[m.selected]
			if err := m.lib.rename(p.name, string(k.title)); err != nil {
				m.failure(err)
				return ""
			}
			if p.name == m.current {
				m.label = m.items()[m.selected].title
			}
			m.keyboard = nil
		default:
			m.keyboard.press(b)
		}
		return ""
	}
	switch b.action {
	case "exit":
		return "exit"
	case "rotate":
		m.view = "rotate"
		m.picks = m.lib.rotation()
	case "manage":
		m.view = "manage"
	case "import", "trash":
		m.view = b.action
		m.savedPage = m.page
		m.page = 0
		m.external = m.lib.sources(m.view == "trash")
	case "view":
		if m.view == "rotate" {
			p := m.items()[b.index]
			idx := slices.Index(m.picks, p.name)
			if idx >= 0 {
				m.picks = slices.Delete(m.picks, idx, idx+1)
			} else if p.bad {
				m.dialog = "bad"
			} else {
				m.picks = append(m.picks, p.name)
			}
		} else {
			m.book = false
			m.open(b.index)
		}
	case "all":
		for _, p := range m.lib.items {
			if !p.bad && !slices.Contains(m.picks, p.name) {
				m.picks = append(m.picks, p.name)
			}
		}
	case "none":
		m.picks = nil
	case "page":
		m.page = min(m.pages()-1, max(0, m.page+b.index))
	case "back":
		if m.selected >= 0 {
			m.selected = -1
			m.preview = nil
		} else if m.view == "import" || m.view == "trash" {
			m.view = "manage"
			m.external = nil
			m.page = min(m.savedPage, m.pages()-1)
		} else {
			m.view = ""
		}
	case "step":
		n := len(m.items())
		m.open((m.selected + b.index + n) % n)
	case "paper":
		m.book = !m.book
	case "shuffle", "sequence":
		if len(m.picks) < 2 {
			m.dialog = "few"
		} else {
			m.dialog = b.action
		}
	case "restore":
		if _, ok := m.lib.find(original); !ok {
			m.dialog = "nooriginal"
		} else {
			m.dialog = "restore"
		}
	case "stock", "remove":
		m.dialog = b.action
	case "rename":
		m.keyboard = newKeyboard(m.items()[m.selected].title)
	case "bring":
		return "bring"
	case "confirm":
		key := m.dialog
		m.dialog = ""
		return key
	case "cancel":
		m.dialog = ""
	case "apply":
		if m.preview == nil {
			m.dialog = "bad"
		} else {
			return m.items()[m.selected].name
		}
	}
	return ""
}
func (m *model) failure(err error) {
	log.Printf("operation failed: %v", err)
	m.dialog = "error"
	switch {
	case errors.Is(err, errInUse):
		m.dialog = "inuse"
	case errors.Is(err, errChanged):
		m.dialog = "changed"
	case errors.Is(err, errConflict):
		m.dialog = "duplicate"
	case errors.Is(err, errInvalid):
		m.dialog = "invalid"
	}
}
func (m *model) edit(key string, enable func(string) error) error {
	p := m.items()[m.selected]
	if key == "remove" {
		if err := m.lib.remove(p.name, m.current, enable); err != nil {
			return err
		}
		m.notice = "已移入回收站"
	} else {
		trash := m.view == "trash"
		name, err := m.lib.bring(p, trash)
		if err != nil {
			return err
		}
		m.view = "manage"
		m.external = nil
		for i, item := range m.lib.items {
			if item.name == name {
				m.page = i / 6
			}
		}
		m.notice = "已添加到图库"
		if trash {
			m.notice = "已恢复到图库"
		}
	}
	m.selected = -1
	m.preview = nil
	m.thumbs = map[string]*image.Gray{}
	m.page = min(m.page, m.pages()-1)
	return nil
}
func message(title, caption string) *sheet {
	s := newSheet()
	s.circle(636, 681, 55, black)
	s.line(612, 681, 630, 699, 5, white)
	s.line(630, 699, 663, 660, 5, white)
	s.center(W/2, 810, 50, black, title)
	s.center(W/2, 907, 36, gray, caption)
	return s
}
