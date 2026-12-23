package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf16"

	"local/pw6gallery/internal/panel"
)

var picker func() ([]string, error)
var interactive bool
var input = bufio.NewReader(os.Stdin)

func ask(prompt string) string {
	fmt.Print(prompt)
	line, _ := input.ReadString('\n')
	return strings.TrimSpace(line)
}

// Explorer returns one full path or a directory followed by null-separated names.
func selected(buf []uint16) []string {
	var parts []string
	start := 0
	for i, v := range buf {
		if v != 0 {
			continue
		}
		if i == start {
			break
		}
		parts = append(parts, string(utf16.Decode(buf[start:i])))
		start = i + 1
	}
	if len(parts) < 2 {
		return parts
	}
	for i := 1; i < len(parts); i++ {
		parts[i] = filepath.Join(parts[0], parts[i])
	}
	return parts[1:]
}

func printProfiles() {
	fmt.Println("Kindle 壁纸助手 · 选择制图尺寸（设备端兼容性还需核对固件和插件）")
	for i, p := range panel.Profiles {
		note := "灰度"
		if p.Color {
			note = "保留彩色"
		}
		if p.ExportOnly {
			note += " · 仅电脑制图"
		}
		fmt.Printf("  %2d. %-4s  %s  (%d × %d)  %s\n", i+1, p.ID, p.Name, p.Width, p.Height, note)
	}
}

func defaultOutput(home string, p panel.Profile) string {
	folder := "Wallpapers-PW6"
	if p.ExportOnly {
		folder = "Export"
	}
	return filepath.Join(home, "Kindle-Wallpapers", p.ID, folder)
}

func run() error {
	list := flag.Bool("list", false, "查看机型、尺寸与制图限制")
	model := flag.String("model", "", "机型代号（用 -list 查看）")
	dir := flag.String("out", "", "输出目录（只填本地目录或实际盘符路径）")
	crop := flag.Bool("crop", false, "居中裁剪铺满屏幕")
	ink := flag.Bool("ink", false, "把白底转为透明")
	flag.Parse()
	if *list {
		printProfiles()
		return nil
	}
	if *model == "" && runtime.GOOS == "windows" {
		interactive = true
		printProfiles()
		choice := ask("输入序号或机型代号：")
		*model = choice
		for i, p := range panel.Profiles {
			if choice == fmt.Sprint(i+1) {
				*model = p.ID
			}
		}
		if _, ok := panel.Lookup(*model); !ok {
			fmt.Println("未选择有效机型，已取消")
			return nil
		}
		if !*crop {
			*crop = strings.EqualFold(ask("居中裁剪铺满？[y/N，默认保留完整画面] "), "y")
		}
		if !*ink {
			*ink = strings.EqualFold(ask("白色转透明？[y/N] "), "y")
		}
	}
	p, ok := panel.Lookup(*model)
	if !ok {
		return errors.New("请用 -model 指定准确机型，例如 pw4、k12、ko3、kc 或 kv，所有选项见 -list")
	}
	files := flag.Args()
	if len(files) == 0 && picker != nil {
		var err error
		files, err = picker()
		if err != nil {
			return err
		}
		if len(files) == 0 {
			return nil
		}
	}
	if len(files) == 0 {
		return errors.New("请指定 PNG 或 JPEG 路径")
	}
	if *dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		*dir = defaultOutput(home, p)
	}
	fmt.Printf("%s · %d × %d\n输出目录  %s\n", p.Name, p.Width, p.Height, *dir)
	failed := 0
	for _, path := range files {
		data, err := prepare(path, options{p, *crop, *ink})
		if err == nil {
			name, written, e := saveUnique(*dir, outputStem(path), data)
			err = e
			if err == nil {
				label := "已跳过相同文件"
				if written {
					label = "已导出"
				}
				fmt.Println(label, name)
			}
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, path, err)
			failed++
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d 个文件处理失败", failed)
	}
	if p.ExportOnly {
		fmt.Println("此机型仅提供电脑制图。原厂固件不满足当前管理器的屏保插件要求，请勿安装本版设备程序。")
		return nil
	}
	fmt.Println("若输出在电脑上，请在资源管理器中将生成的 PNG 复制到 Kindle 的 Wallpapers-PW6，遇到同名文件不要覆盖。")
	return nil
}
func main() {
	err := run()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	if interactive {
		ask("按回车退出…")
	}
	if err != nil {
		os.Exit(1)
	}
}
