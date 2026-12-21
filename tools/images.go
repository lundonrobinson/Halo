//go:build ignore

// Renders Halo's surfaces with sample numbers, using the app's own drawing code.
// Usage: go run tools/images.go OUTDIR
package main

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"

	"github.com/lundonrobinson/Halo/internal/draw"
)

func save(name string, c *draw.Canvas) {
	m := image.NewRGBA(image.Rect(0, 0, c.W, c.H))
	for i := 0; i < len(c.Pix); i += 4 {
		m.Pix[i], m.Pix[i+1], m.Pix[i+2], m.Pix[i+3] = c.Pix[i+2], c.Pix[i+1], c.Pix[i], c.Pix[i+3]
	}
	f, err := os.Create(filepath.Join(os.Args[1], name+".png"))
	if err != nil {
		panic(err)
	}
	if err := png.Encode(f, m); err != nil {
		panic(err)
	}
	f.Close()
}

func view(s, w float64, sr, wr string) *draw.View {
	return &draw.View{
		Session: draw.Meter{Pct: s, Label: fmt.Sprintf("%.0f%%", s), Reset: sr},
		Week:    draw.Meter{Pct: w, Label: fmt.Sprintf("%.0f%%", w), Reset: wr},
	}
}

func main() {
	states := map[string]*draw.View{
		"calm":  view(42, 18, "2h 14m", "3d 6h"),
		"amber": view(81, 47, "1h 5m", "2d 11h"),
		"red":   view(94, 78, "38m", "1d 2h"),
		"new":   {Title: "Not connected", Sub: "Click to set up"},
	}
	for n, v := range states {
		save("widget-"+n, draw.Widget(3, v))
		save("tray-"+n, draw.Tray(96, v))
	}
	h := *states["calm"]
	h.Hover = true
	save("widget-hover", draw.Widget(3, &h))

	f := *states["calm"]
	f.Session.Reset, f.Week.Reset = "Resets in 2h 14m", "Resets Thu 09:00"
	f.Pace, f.Updated, f.Button = "On pace for 76%", "Updated just now", "Hide widget"
	save("flyout", draw.Flyout(3, &f))
	save("icon", draw.AppIcon(256))

	// Demo: usage climbing through a session.
	const n = 120
	for i := 0; i < n; i++ {
		t := math.Min(1, float64(i)/90)
		t = t * t * (3 - 2*t)
		left := int(300 - 262*t)
		v := view(6+88*t, 31+9*t, fmt.Sprintf("%dh %dm", left/60, left%60), fmt.Sprintf("3d %dh", 5+left/60))
		if left < 60 {
			v.Session.Reset = fmt.Sprintf("%dm", left)
		}
		save(fmt.Sprintf("frame-%03d", i), draw.Widget(3, v))
	}
}
