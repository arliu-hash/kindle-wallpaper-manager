package main

import (
	"fmt"
	"image"
	"image/draw"
	"local/pw6gallery/internal/panel"
)

// The UI and hit targets use a single 1272x1696 logical canvas. Portrait
// pixels are sent to screensaver_draw; only X11 coordinates may be rotated.
type display struct {
	panel.Size
	rotated bool
	content image.Rectangle
}

func newDisplay(w, h int) (display, error) {
	p, ok := panel.Match(w, h)
	if !ok {
		return display{}, fmt.Errorf("unsupported X11 viewport %dx%d; unknown portrait or transposed geometry", w, h)
	}
	// Fit in both dimensions. Oasis 3 needs side margins, whereas
	// 1072x1448 screens have small margins above and below the UI.
	cw, ch := min(p.Width, p.Height*W/H), min(p.Height, p.Width*H/W)
	left, top := (p.Width-cw)/2, (p.Height-ch)/2
	return display{p, w > h, image.Rect(left, top, left+cw, top+ch)}, nil
}

func (d display) point(x, y int) (int, int) {
	if d.rotated {
		x, y = y, d.Height-1-x
	}
	if !image.Pt(x, y).In(d.content) {
		return -1, -1
	}
	// Map pixel centres. Outside taps cancel the gesture, never clamp to a button.
	return (2*(x-d.content.Min.X) + 1) * W / (2 * d.content.Dx()), (2*(y-d.content.Min.Y) + 1) * H / (2 * d.content.Dy())
}

func (d display) edgeX(x int) int {
	return d.content.Min.X + (x*d.content.Dx()+W-1)/W
}

func (d display) edgeY(y int) int {
	return d.content.Min.Y + (y*d.content.Dy()+H-1)/H
}

func (d display) panelHeight(bounds string) (int, error) {
	var x, y, w, h int
	n, err := fmt.Sscanf(bounds, "%d:%d:%d:%d", &x, &y, &w, &h)
	if err != nil || n != 4 {
		// Older PW6 builds do not always expose LIPC bounds.
		if d.Width == W && d.Height == H && bounds == "" {
			return 850, nil
		}
		return 0, fmt.Errorf("unavailable keyboard bounds")
	}
	top := -1
	if x >= 0 && x <= d.Width/2 && w >= d.Width/2 && w <= d.Width-x && y > 0 && y < d.Height && h > 0 && h <= d.Height-y {
		top = y
	} else if d.rotated && x == 0 && w > 0 && w < d.Height && y >= 0 && y <= d.Width/2 && h >= d.Width/2 && h <= d.Width-y {
		top = d.Height - w
	}
	if top < d.edgeY(700) || top > d.edgeY(H-240) {
		return 0, fmt.Errorf("keyboard geometry incompatible with %dx%d panel", d.Width, d.Height)
	}
	return top, nil
}

// Each axis uses fixed-point bilinear sampling. Precompute positions once
// per repaint, keeping the ARM inner loop free of divisions and allocations.
type sample struct{ a, b, t int }

func axis(start, n, src, dst int) []sample {
	out := make([]sample, n)
	for i := range out {
		v := min((src-1)*256, max(0, ((start+i)*2+1)*src*128/dst-128))
		out[i] = sample{v >> 8, min(src-1, (v>>8)+1), v & 255}
	}
	return out
}

// raster returns a portrait image with physical bounds. A partial repaint
// uses the same origin and weights as a full one, including the bar offsets.
func (d display) raster(src *image.Gray, logical image.Rectangle, height int) *image.Gray {
	logical = logical.Intersect(src.Bounds())
	clip := image.Rect(0, 0, d.Width, height)
	if logical.Empty() {
		return image.NewGray(image.Rectangle{})
	}
	if d.Width == W && d.Height == H {
		return src.SubImage(logical.Intersect(clip)).(*image.Gray)
	}
	r := clip
	if logical != src.Bounds() {
		// Include the edge pixels affected by adjacent filter samples.
		r = image.Rect(d.edgeX(logical.Min.X)-1, d.edgeY(logical.Min.Y)-1,
			d.edgeX(logical.Max.X)+1, d.edgeY(logical.Max.Y)+1).Intersect(clip)
	}
	out := image.NewGray(r)
	if r.Empty() {
		return out
	}
	body := r.Intersect(d.content)
	if body != r {
		draw.Draw(out, r, ink(white), image.Point{}, draw.Src)
	}
	if body.Empty() {
		return out
	}
	xs := axis(body.Min.X-d.content.Min.X, body.Dx(), W, d.content.Dx())
	ys := axis(body.Min.Y-d.content.Min.Y, body.Dy(), H, d.content.Dy())
	for row, y := range ys {
		a, b := src.Pix[y.a*src.Stride:], src.Pix[y.b*src.Stride:]
		line := out.Pix[out.PixOffset(body.Min.X, body.Min.Y+row):]
		for col, x := range xs {
			lo := int(a[x.a])*(256-x.t) + int(a[x.b])*x.t
			hi := int(b[x.a])*(256-x.t) + int(b[x.b])*x.t
			line[col] = byte((lo*(256-y.t) + hi*y.t + 32768) >> 16)
		}
	}
	return out
}
