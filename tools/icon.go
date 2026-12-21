//go:build ignore

// Writes the app icon as PNGs, one per size.
package main

import (
	"fmt"
	"image"
	"image/png"
	"os"

	"github.com/lundonrobinson/Halo/internal/draw"
)

func main() {
	for _, n := range []int{16, 24, 32, 48, 64, 256} {
		c := draw.AppIcon(n)
		m := image.NewRGBA(image.Rect(0, 0, n, n))
		for i := 0; i < len(c.Pix); i += 4 {
			m.Pix[i], m.Pix[i+1], m.Pix[i+2], m.Pix[i+3] = c.Pix[i+2], c.Pix[i+1], c.Pix[i], c.Pix[i+3]
		}
		f, _ := os.Create(fmt.Sprintf("%s/%03d.png", os.Args[1], n))
		png.Encode(f, m)
		f.Close()
	}
}
