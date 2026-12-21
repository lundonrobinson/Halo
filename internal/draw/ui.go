package draw

// Everything Halo shows, in device-independent units.

const (
	Pad      = 12 // transparent margin holding the shadow
	WidgetW  = 176 + 2*Pad
	WidgetH  = 54 + 2*Pad
	FlyoutW  = 268 + 2*Pad
	FlyoutH  = 158 + 2*Pad
	CloseBox = 20
)

type Meter struct {
	Pct   float64 // 0..100, animated
	Label string  // "42%"
	Reset string  // "2h 14m"
	Known bool
}

type View struct {
	Session, Week Meter
	Title, Sub    string // shown instead of the meters when Title is set
	Pace, Updated string
	Hover, HotX   bool // pointer over widget / over the close button
	Button        string
	HotButton     bool
}

var (
	ink   = Hex(0xF4F5F8, 1)
	soft  = Hex(0xA9ADBA, 1)
	track = RGBA{1, 1, 1, .09}

	aqua   = [2]RGBA{Hex(0x8CF7D6, 1), Hex(0x2FC3EA, 1)}
	violet = [2]RGBA{Hex(0xCDBDFF, 1), Hex(0x8B6DFF, 1)}
	amber  = [2]RGBA{Hex(0xFFDD87, 1), Hex(0xFF9E3D, 1)}
	red    = [2]RGBA{Hex(0xFF9C8C, 1), Hex(0xFF4760, 1)}
)

func palette(pct float64, base [2]RGBA) [2]RGBA {
	switch {
	case pct >= 90:
		return red
	case pct >= 75:
		return amber
	}
	return base
}

func New(w, h, s float64) *Canvas {
	c := &Canvas{W: int(w*s + .5), H: int(h*s + .5), S: s}
	c.Pix = make([]byte, c.W*c.H*4)
	return c
}

func (c *Canvas) rings(cx, cy, r, th, gap, glow float64, v *View) {
	s, w := palette(v.Session.Pct, aqua), palette(v.Week.Pct, violet)
	c.Ring(cx, cy, r, th, v.Session.Pct/100, s[0], s[1], track, glow)
	c.Ring(cx, cy, r-th-gap, th, v.Week.Pct/100, w[0], w[1], track, glow)
}

func (c *Canvas) column(x, y float64, name string, m Meter, base [2]RGBA) {
	k := palette(m.Pct, base)
	c.Text(x, y+15, 9.5, false, .1, Left, k[0], name)
	c.Text(x, y+30.5, 16, true, -.3, Left, ink, m.Label)
	c.Text(x, y+43, 9.5, false, 0, Left, soft, m.Reset)
}

func Widget(s float64, v *View) *Canvas {
	c := New(WidgetW, WidgetH, s)
	const x, y, w, h = Pad, Pad, WidgetW - 2*Pad, WidgetH - 2*Pad
	c.Card(x, y, w, h, 17, Pad)
	c.rings(x+28, y+27, 17.5, 4, 2.2, 2.2, v)
	if v.Title != "" {
		c.Text(x+57, y+25, 12, true, 0, Left, ink, v.Title)
		c.Text(x+57, y+38.5, 9.5, false, 0, Left, soft, v.Sub)
	} else {
		c.column(x+57, y, "Session", v.Session, aqua)
		c.column(x+115, y, "Week", v.Week, violet)
	}
	if v.Hover {
		bx, by := float64(x+w-CloseBox+3), float64(y+CloseBox-6)
		k := soft
		if v.HotX {
			k = ink
		}
		c.Round(bx-7, by-7, 14, 14, 7, Mix(Hex(0x2B2E38, 1), Hex(0x4A4E5C, 1), b2f(v.HotX)))
		c.Line(bx-2.3, by-2.3, bx+2.3, by+2.3, 1.2, k)
		c.Line(bx+2.3, by-2.3, bx-2.3, by+2.3, 1.2, k)
	}
	return c
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// FlyoutButton is the hit box of the flyout's button, in units.
func FlyoutButton() (x, y, w, h float64) {
	return FlyoutW - Pad - 14 - 88, FlyoutH - Pad - 12 - 24, 88, 24
}

func Flyout(s float64, v *View) *Canvas {
	c := New(FlyoutW, FlyoutH, s)
	const x, y, w, h = Pad, Pad, FlyoutW - 2*Pad, FlyoutH - 2*Pad
	c.Card(x, y, w, h, 18, Pad)
	const cx, cy = x + 56, y + 57
	c.rings(cx, cy, 39, 7, 3, 4, v)
	if v.Title != "" {
		c.Text(x+113, y+54, 14, true, 0, Left, ink, v.Title)
		c.Text(x+113, y+71, 10.5, false, 0, Left, soft, v.Sub)
	} else {
		c.Text(cx, cy+5.8, 16, true, -.4, Center, ink, v.Session.Label)
		row := func(ty float64, name string, m Meter, base [2]RGBA) {
			k := palette(m.Pct, base)
			c.Text(x+113, ty, 11, false, 0, Left, k[0], name)
			c.Text(x+w-16, ty, 13, true, -.2, Right, ink, m.Label)
			c.Text(x+113, ty+14.5, 10.5, false, 0, Left, soft, m.Reset)
		}
		row(y+34, "Session", v.Session, aqua)
		row(y+72, "Week", v.Week, violet)
	}
	c.Round(x+14, y+111, w-28, 1/s, 0, RGBA{1, 1, 1, .09})
	if v.Pace != "" {
		c.Text(x+16, y+130, 10.5, false, 0, Left, ink, v.Pace)
	}
	c.Text(x+16, y+144.5, 9.5, false, 0, Left, soft, v.Updated)
	bx, by, bw, bh := FlyoutButton()
	c.Round(bx, by, bw, bh, 8, RGBA{1, 1, 1, .09 + .08*b2f(v.HotButton)})
	c.Text(bx+bw/2, by+15.6, 10.5, false, 0, Center, ink, v.Button)
	return c
}

// Tray draws the notification-area icon: session ring around a weekly pie.
func Tray(px int, v *View) *Canvas {
	s := float64(px) / 16
	c := New(16, 16, s)
	a, w := palette(v.Session.Pct, aqua), palette(v.Week.Pct, violet)
	c.Ring(8, 8, 6.6, 2.4, v.Session.Pct/100, a[0], a[1], Hex(0x8A8F9E, .42), 0)
	c.Pie(8, 8, 3.5, v.Week.Pct/100, w[1], Hex(0x8A8F9E, .42))
	return c
}

// AppIcon is the program icon, any size.
func AppIcon(px int) *Canvas {
	c := New(32, 32, float64(px)/32)
	c.Round(1, 1, 30, 30, 8, Hex(0x15171C, 1))
	c.Ring(16, 16, 9.6, 3.4, .68, aqua[0], aqua[1], RGBA{1, 1, 1, .13}, 1.6)
	c.Pie(16, 16, 4.8, .38, violet[1], RGBA{1, 1, 1, .13})
	return c
}
