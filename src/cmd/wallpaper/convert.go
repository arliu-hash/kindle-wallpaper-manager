// Command wallpaper prepares PNGs locally. It never edits source files or
// communicates with the device firmware.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"local/pw6gallery/internal/panel"
)

type options struct {
	device    panel.Profile
	crop, ink bool
}

// Sample premultiplied colour so transparent edge pixels do not acquire a halo.
func render(src image.Image, o options) *image.NRGBA {
	w, h := o.device.Width, o.device.Height
	b := src.Bounds()
	sx, sy := float64(b.Dx())/float64(w), float64(b.Dy())/float64(h)
	ratio := max(sx, sy)
	if o.crop {
		ratio = min(sx, sy)
	}
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		v := (float64(y)+0.5-float64(h)/2)*ratio + float64(b.Dy())/2
		if v < 0 || v >= float64(b.Dy()) {
			continue
		}
		v = max(0, v-0.5)
		y0 := int(v) + b.Min.Y
		y1 := min(y0+1, b.Max.Y-1)
		fy := v - math.Floor(v)
		for x := 0; x < w; x++ {
			u := (float64(x)+0.5-float64(w)/2)*ratio + float64(b.Dx())/2
			if u < 0 || u >= float64(b.Dx()) {
				continue
			}
			u = max(0, u-0.5)
			x0 := int(u) + b.Min.X
			x1 := min(x0+1, b.Max.X-1)
			fx := u - math.Floor(u)
			var lum, alpha, red, green, blue float64
			add := func(i, j int, weight float64) {
				r, g, b, a := src.At(i, j).RGBA()
				alpha += float64(a) * weight
				if o.device.Color {
					red += float64(r) * weight
					green += float64(g) * weight
					blue += float64(b) * weight
				} else {
					lum += float64(77*r+150*g+29*b) * weight / 256
				}
			}
			add(x0, y0, (1-fx)*(1-fy))
			add(x1, y0, fx*(1-fy))
			add(x0, y1, (1-fx)*fy)
			add(x1, y1, fx*fy)
			if alpha == 0 {
				continue
			}
			if o.device.Color {
				// Remove only the neutral white component from premultiplied
				// RGB. A saturated colour keeps its hue and original opacity.
				if o.ink {
					neutral := min(red, green, blue)
					alpha -= neutral
					red -= neutral
					green -= neutral
					blue -= neutral
				}
				if alpha < 128.5 {
					continue
				}
				component := func(c float64) uint8 { return byte(math.Round(min(255, 255*c/alpha))) }
				dst.SetNRGBA(x, y, color.NRGBA{component(red), component(green), component(blue), byte(math.Round(alpha / 257))})
				continue
			}
			gray := byte(math.Round(min(255, 255*lum/alpha)))
			if o.ink {
				alpha = max(0, alpha-lum)
				gray = 0
			}
			dst.SetNRGBA(x, y, color.NRGBA{gray, gray, gray, byte(math.Round(alpha / 257))})
		}
	}
	return dst
}

func prepare(path string, o options) ([]byte, error) {
	st, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() || st.Size() > 128<<20 {
		return nil, errors.New("需要 128 MiB 以内的普通图片文件")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	cfg, kind, err := image.DecodeConfig(f)
	if err != nil || (kind != "png" && kind != "jpeg") || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 32768 || cfg.Height > 32768 || int64(cfg.Width)*int64(cfg.Height) > 50000000 {
		return nil, errors.New("仅支持不超过 5000 万像素的 PNG 或 JPEG")
	}
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	src, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err = png.Encode(&out, render(src, o)); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func outputStem(path string) string {
	stem := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	stem = strings.Map(func(c rune) rune {
		if unicode.IsControl(c) || strings.ContainsRune("<>:\"/\\|?*", c) {
			return '-'
		}
		return c
	}, stem)
	stem = strings.Trim(stem, ". ")
	for len(stem) > 180 {
		_, n := utf8.DecodeLastRuneInString(stem)
		stem = stem[:len(stem)-n]
	}
	if stem == "" {
		return "Wallpaper"
	}
	head, _, _ := strings.Cut(strings.ToUpper(stem), ".")
	switch head {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return "WP-" + stem
	}
	if strings.HasPrefix(head, "LPT") || strings.HasPrefix(head, "COM") {
		return "WP-" + stem
	}
	return stem
}

// Exclusive creation avoids even a transient overwrite on FAT volumes.
// Do not follow a pre-existing link when checking for identical output.
func saveUnique(dir, stem string, data []byte) (string, bool, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", false, err
	}
	st, err := os.Lstat(dir)
	if err != nil || !st.IsDir() {
		return "", false, errors.New("输出目录不可用")
	}
	for i := 1; i <= 10000; i++ {
		name := stem + ".png"
		if i != 1 {
			name = fmt.Sprintf("%s-%d.png", stem, i)
		}
		path := filepath.Join(dir, name)
		f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if os.IsExist(e) {
			if st, err := os.Lstat(path); err == nil && st.Mode().IsRegular() && st.Size() == int64(len(data)) {
				if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, data) {
					return path, false, nil
				}
			}
			continue
		}
		if e != nil {
			return "", false, e
		}
		if _, e = f.Write(data); e == nil {
			e = f.Sync()
		}
		if ce := f.Close(); e == nil {
			e = ce
		}
		if e != nil {
			os.Remove(path)
			return "", false, e
		}
		b, e := os.ReadFile(path)
		if e != nil || !bytes.Equal(data, b) {
			return "", false, fmt.Errorf("写入后校验失败，请检查 %s", path)
		}
		return path, true, nil
	}
	return "", false, errors.New("同名文件过多")
}
