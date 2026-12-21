// Package draw is a tiny software renderer: antialiased rings, rounded
// rectangles and text, straight into a premultiplied BGRA buffer.
package draw

import "math"

type RGBA struct{ R, G, B, A float64 } // 0..1, straight alpha

func Hex(v uint32, a float64) RGBA {
	return RGBA{float64(v>>16&255) / 255, float64(v>>8&255) / 255, float64(v&255) / 255, a}
}

func Mix(a, b RGBA, t float64) RGBA {
	t = clamp(t)
	return RGBA{a.R + (b.R-a.R)*t, a.G + (b.G-a.G)*t, a.B + (b.B-a.B)*t, a.A + (b.A-a.A)*t}
}

func clamp(v float64) float64 { return math.Max(0, math.Min(1, v)) }

// Canvas draws in device-independent units multiplied by S.
type Canvas struct {
	W, H int // pixels
	S    float64
	Pix  []byte
}

func (c *Canvas) blend(i int, k RGBA, cov float64) {
	a := k.A * cov
	if a <= 0 {
		return
	}
	p := c.Pix[i : i+4]
	ia := 1 - a
	p[0] = byte(k.B*a*255 + float64(p[0])*ia + .5)
	p[1] = byte(k.G*a*255 + float64(p[1])*ia + .5)
	p[2] = byte(k.R*a*255 + float64(p[2])*ia + .5)
	p[3] = byte(a*255 + float64(p[3])*ia + .5)
}

// shade calls f for every pixel centre in the box (units); f returns colour and coverage.
func (c *Canvas) shade(x0, y0, x1, y1 float64, f func(x, y float64) (RGBA, float64)) {
	px0, py0 := max(0, int(x0*c.S)-1), max(0, int(y0*c.S)-1)
	px1, py1 := min(c.W, int(x1*c.S)+2), min(c.H, int(y1*c.S)+2)
	for y := py0; y < py1; y++ {
		for x := px0; x < px1; x++ {
			k, cov := f((float64(x)+.5)/c.S, (float64(y)+.5)/c.S)
			c.blend((y*c.W+x)*4, k, cov)
		}
	}
}

func sdRound(x, y, x0, y0, w, h, r float64) float64 {
	dx := math.Abs(x-x0-w/2) - w/2 + r
	dy := math.Abs(y-y0-h/2) - h/2 + r
	return math.Hypot(math.Max(dx, 0), math.Max(dy, 0)) + math.Min(math.Max(dx, dy), 0) - r
}

func (c *Canvas) aa(d float64) float64 { return clamp(.5 - d*c.S) }

// Card is the glass panel: soft shadow, vertical gradient, hairline rim.
func (c *Canvas) Card(x, y, w, h, r, shadow float64) {
	top, bot := Hex(0x1D1F26, .97), Hex(0x101116, .97)
	c.shade(x-shadow, y-shadow, x+w+shadow, y+h+shadow, func(px, py float64) (RGBA, float64) {
		in := c.aa(sdRound(px, py, x, y, w, h, r))
		d := clamp(1 - math.Max(0, sdRound(px, py-shadow*.22, x, y, w, h, r))/(shadow*.75))
		return RGBA{0, 0, 0, .42 * d * d}, 1 - in
	})
	c.shade(x, y, x+w, y+h, func(px, py float64) (RGBA, float64) {
		return Mix(top, bot, (py-y)/h), c.aa(sdRound(px, py, x, y, w, h, r))
	})
	line := 1 / c.S
	c.shade(x, y, x+w, y+h, func(px, py float64) (RGBA, float64) {
		d := sdRound(px, py, x, y, w, h, r)
		return RGBA{1, 1, 1, .17 - .11*clamp((py-y)/h)}, c.aa(d) - c.aa(d+line)
	})
}

func (c *Canvas) Round(x, y, w, h, r float64, k RGBA) {
	c.shade(x, y, x+w, y+h, func(px, py float64) (RGBA, float64) { return k, c.aa(sdRound(px, py, x, y, w, h, r)) })
}

// Ring draws a track and a clockwise-from-top gradient arc with round caps.
func (c *Canvas) Ring(cx, cy, r, th, frac float64, a, b, track RGBA, glow float64) {
	m := r + th + glow*2
	frac = clamp(frac)
	ang := frac * 2 * math.Pi
	ex, ey := cx+r*math.Sin(ang), cy-r*math.Cos(ang)
	c.shade(cx-m, cy-m, cx+m, cy+m, func(x, y float64) (RGBA, float64) {
		return track, c.aa(math.Abs(math.Hypot(x-cx, y-cy)-r) - th/2)
	})
	if frac <= 0 {
		return
	}
	arc := func(x, y float64) (d, t float64) {
		p := math.Atan2(x-cx, cy-y)
		if p < 0 {
			p += 2 * math.Pi
		}
		if p <= ang {
			return math.Abs(math.Hypot(x-cx, y-cy)-r) - th/2, p / ang
		}
		d0, d1 := math.Hypot(x-cx, y-cy+r), math.Hypot(x-ex, y-ey)
		if d0 < d1 {
			return d0 - th/2, 0
		}
		return d1 - th/2, 1
	}
	if glow > 0 {
		c.shade(cx-m, cy-m, cx+m, cy+m, func(x, y float64) (RGBA, float64) {
			d, t := arc(x, y)
			k := Mix(a, b, t)
			k.A = .30 * math.Exp(-math.Pow(math.Max(d, 0)/glow, 2))
			return k, 1
		})
	}
	c.shade(cx-m, cy-m, cx+m, cy+m, func(x, y float64) (RGBA, float64) {
		d, t := arc(x, y)
		return Mix(a, b, t), c.aa(d)
	})
}

// Pie fills a clockwise-from-top wedge.
func (c *Canvas) Pie(cx, cy, r, frac float64, k, track RGBA) {
	c.shade(cx-r, cy-r, cx+r, cy+r, func(x, y float64) (RGBA, float64) {
		p := math.Atan2(x-cx, cy-y) / (2 * math.Pi)
		if p < 0 {
			p++
		}
		col := track
		if p <= clamp(frac) && frac > 0 {
			col = k
		}
		return col, c.aa(math.Hypot(x-cx, y-cy) - r)
	})
}

func (c *Canvas) Line(x0, y0, x1, y1, th float64, k RGBA) {
	c.shade(math.Min(x0, x1)-th, math.Min(y0, y1)-th, math.Max(x0, x1)+th, math.Max(y0, y1)+th, func(x, y float64) (RGBA, float64) {
		dx, dy := x1-x0, y1-y0
		t := clamp(((x-x0)*dx + (y-y0)*dy) / (dx*dx + dy*dy))
		return k, c.aa(math.Hypot(x-x0-t*dx, y-y0-t*dy) - th/2)
	})
}
