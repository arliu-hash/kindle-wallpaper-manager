package main

import (
	_ "embed"
	"fmt"
	"image"
	"image/draw"
	"strings"
)

//go:embed pinyin.txt
var lexicon string
var hanzi = map[string][]rune{}

func init() {
	for _, line := range strings.Split(lexicon, "\n") {
		if py, chars, ok := strings.Cut(line, " "); ok {
			hanzi[py] = []rune(chars)
		}
	}
}

type keyboard struct {
	title              []rune
	mode, compose, tip string
	page               int
	replace, upper     bool
}

func newKeyboard(title string) *keyboard {
	r := []rune(title)
	return &keyboard{title: r[:min(12, len(r))], mode: "py", replace: true}
}
func (k *keyboard) add(c rune) {
	if k.replace {
		k.title = nil
		k.replace = false
	}
	if len(k.title) < 12 {
		k.title = append(k.title, c)
	} else {
		k.tip = "已到十二字上限"
	}
	k.compose = ""
	k.page = 0
}
func (k *keyboard) press(b hit) {
	k.tip = ""
	switch b.action {
	case "clear":
		k.title = nil
		k.replace = false
		k.compose = ""
		k.page = 0
	case "delete":
		k.replace = false
		if len(k.compose) > 0 {
			k.compose = k.compose[:len(k.compose)-1]
			k.page = 0
		} else if len(k.title) > 0 {
			k.title = k.title[:len(k.title)-1]
		}
	case "char":
		c := rune(b.index)
		if k.mode == "py" && c >= 'a' && c <= 'z' {
			if len(k.compose) < 6 {
				k.compose += string(c)
				k.page = 0
			}
		} else {
			k.add(c)
		}
	case "candidate":
		k.add(rune(b.index))
	case "more":
		k.page += b.index
	case "py", "en", "num":
		k.mode = b.action
		k.compose = ""
		k.page = 0
	case "upper":
		k.upper = !k.upper
	}
}
func (k *keyboard) render(p picture, thumb *image.Gray) *sheet {
	s := newSheet()
	s.back("取消")
	s.center(636, 77, 50, black, "重命名")
	s.text(1052, 77, 36, black, "系统键盘")
	s.target(button(990, 0, 270, 135, "native", 0))
	s.fill(52, 137, 1168, 3, black)
	if thumb != nil {
		small := scale(thumb, 222, 296, nil)
		draw.Draw(s.Gray, image.Rect(55, 193, 277, 489), small, image.Point{}, draw.Src)
	}
	s.box(53, 191, 226, 300, 2, gray)
	s.text(333, 222, 36, gray, "图库名称")
	s.text(1032, 222, 32, gray, fmt.Sprintf("%d / 12", len(k.title)))
	if k.replace {
		s.fill(333, 290, width(42, string(k.title))+20, 81, black)
		s.text(343, 330, 42, white, string(k.title))
	} else {
		s.text(333, 330, 42, black, string(k.title))
		s.fill(340+width(42, string(k.title)), 305, 3, 51, black)
	}
	s.fill(333, 396, 878, 3, black)
	note := "仅修改显示名称，原文件名保留"
	if k.replace {
		note = "输入新名称可替换，退格可逐字修改"
	}
	if k.tip != "" {
		note = k.tip
	}
	s.text(333, 453, 32, gray, note)
	for i, key := range []string{"py", "en", "num"} {
		s.cta(button(52+231*i, 550, 210, 94, key, 0), []string{"拼音", "英文", "数字"}[i], k.mode == key)
	}
	s.cta(button(1010, 550, 210, 94, "clear", 0), "清空", false)
	rows := []string{"qwertyuiop", "asdfghjkl", "zxcvbnm"}
	switch k.mode {
	case "py":
		if k.compose == "" {
			s.text(56, 764, 36, gray, "输入单字拼音后点选汉字，绿的拼音为 lv")
		} else {
			s.text(56, 707, 36, black, k.compose)
			choices := hanzi[k.compose]
			start := k.page * 8
			if len(choices) == 0 {
				s.text(56, 818, 32, gray, "请继续输入拼音或退格修改")
			} else {
				s.text(1020, 708, 32, gray, fmt.Sprintf("%d / %d", k.page+1, (len(choices)+7)/8))
				for i := start; i < min(len(choices), start+8); i++ {
					x := 112 + (i-start)*115
					s.center(x, 814, 42, black, string(choices[i]))
					s.target(button(x-56, 752, 112, 117, "candidate", int(choices[i])))
				}
				for _, dir := range []int{-1, 1} {
					x := 1099 + dir*65
					if dir < 0 && start > 0 || dir > 0 && start+8 < len(choices) {
						s.arrow(x, 814, dir, black)
						s.target(button(x-51, 752, 102, 117, "more", dir))
					} else {
						s.arrow(x, 814, dir, 171)
					}
				}
			}
		}
	case "en":
		if k.upper {
			for i, r := range rows {
				rows[i] = strings.ToUpper(r)
			}
		}
		s.cta(button(52, 714, 277, 112, "upper", 0), "大写", k.upper)
		s.text(380, 769, 36, gray, "点大写可切换大小写")
	case "num":
		rows = []string{"12345", "67890", "-_.·+"}
		s.text(52, 764, 36, gray, "数字与符号")
	}
	for j, row := range rows {
		chars := []rune(row)
		step := 118
		if k.mode == "num" {
			step = 236
		}
		for i, c := range chars {
			x := (W-len(chars)*step)/2 + i*step + 5
			s.cta(button(x, 898+j*144, step-10, 127, "char", int(c)), string(c), false)
		}
	}
	s.cta(button(52, 1337, 330, 115, "delete", 0), "退格", false)
	s.cta(button(400, 1337, 472, 115, "char", int(' ')), "空格", false)
	s.cta(button(890, 1337, 330, 115, "char", int('·')), "间隔号", false)
	s.cta(button(52, 1526, 1168, 118, "save", 0), "保存名称", true)
	return s
}
