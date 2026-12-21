package draw

import "math"

const (
	Left = iota
	Center
	Right
)

func font(bold bool) map[rune]glyph {
	if bold {
		return fontSemiBold
	}
	return fontMedium
}

func TextWidth(s string, size float64, bold bool, track float64) float64 {
	w, f := 0.0, font(bold)
	for _, r := range s {
		w += float64(f[r].adv)*size/1000 + track
	}
	return w - track
}

// Text draws s with its baseline at y and returns its width.
func (c *Canvas) Text(x, y, size float64, bold bool, track float64, align int, k RGBA, s string) float64 {
	w := TextWidth(s, size, bold, track)
	switch align {
	case Center:
		x -= w / 2
	case Right:
		x -= w
	}
	y = math.Round(y*c.S) / c.S // crisp baselines
	f := font(bold)
	for _, r := range s {
		g := f[r]
		c.glyph(g, x, y, size, k)
		x += float64(g.adv)*size/1000 + track
	}
	return w
}

func (c *Canvas) glyph(g glyph, ox, oy, size float64, k RGBA) {
	if g.ops == "" {
		return
	}
	s := size * c.S / 1000
	minx, miny, maxx, maxy := 1e9, 1e9, -1e9, -1e9
	for i := 0; i < len(g.pts); i += 2 {
		x, y := ox*c.S+float64(g.pts[i])*s, oy*c.S-float64(g.pts[i+1])*s
		minx, maxx = math.Min(minx, x), math.Max(maxx, x)
		miny, maxy = math.Min(miny, y), math.Max(maxy, y)
	}
	bx, by := math.Floor(minx), math.Floor(miny)
	w, h := int(maxx-bx)+3, int(maxy-by)+2
	acc := make([]float64, w*h+2)
	line := func(x0, y0, x1, y1 float64) {
		if y0 == y1 {
			return
		}
		dir := 1.0
		if y0 > y1 {
			dir, x0, y0, x1, y1 = -1, x1, y1, x0, y0
		}
		dxdy := (x1 - x0) / (y1 - y0)
		x := x0
		for yi := int(y0); yi < h && float64(yi) < y1; yi++ {
			row := yi * w
			dy := math.Min(float64(yi+1), y1) - math.Max(float64(yi), y0)
			xn := x + dxdy*dy
			d := dy * dir
			a, b := math.Min(x, xn), math.Max(x, xn)
			af := math.Floor(a)
			ai, bc := int(af), int(math.Ceil(b))
			if bc <= ai+1 {
				m := .5*(x+xn) - af
				acc[row+ai] += d - d*m
				acc[row+ai+1] += d * m
			} else {
				inv := 1 / (b - a)
				f0 := a - af
				a0 := .5 * inv * (1 - f0) * (1 - f0)
				f1 := b - float64(bc) + 1
				am := .5 * inv * f1 * f1
				acc[row+ai] += d * a0
				if bc == ai+2 {
					acc[row+ai+1] += d * (1 - a0 - am)
				} else {
					a1 := inv * (1.5 - f0)
					acc[row+ai+1] += d * (a1 - a0)
					for xi := ai + 2; xi < bc-1; xi++ {
						acc[row+xi] += d * inv
					}
					a2 := a1 + float64(bc-ai-3)*inv
					acc[row+bc-1] += d * (1 - a2 - am)
				}
				acc[row+bc] += d * am
			}
			x = xn
		}
	}
	i := 0
	pt := func() (float64, float64) {
		x, y := ox*c.S+float64(g.pts[i])*s-bx, oy*c.S-float64(g.pts[i+1])*s-by
		i += 2
		return x, y
	}
	var sx, sy, x, y float64
	for _, op := range g.ops {
		switch op {
		case 'M':
			x, y = pt()
			sx, sy = x, y
		case 'L':
			nx, ny := pt()
			line(x, y, nx, ny)
			x, y = nx, ny
		case 'Q':
			cx, cy := pt()
			ex, ey := pt()
			px, py := x, y
			for n := 1; n <= 6; n++ {
				t := float64(n) / 6
				u := 1 - t
				nx, ny := u*u*x+2*u*t*cx+t*t*ex, u*u*y+2*u*t*cy+t*t*ey
				line(px, py, nx, ny)
				px, py = nx, ny
			}
			x, y = ex, ey
		case 'Z':
			line(x, y, sx, sy)
			x, y = sx, sy
		}
	}
	for yy := 0; yy < h; yy++ {
		sum := 0.0
		Y := int(by) + yy
		for xx := 0; xx < w; xx++ {
			sum += acc[yy*w+xx]
			X := int(bx) + xx
			if X >= 0 && Y >= 0 && X < c.W && Y < c.H {
				c.blend((Y*c.W+X)*4, k, math.Min(1, math.Abs(sum)))
			}
		}
	}
}
