package draw

import "testing"

func TestEverySurfaceRenders(t *testing.T) {
	for _, s := range []float64{1, 1.25, 1.5, 1.75, 2, 3} {
		for _, p := range []float64{0, .2, 50, 75, 99.9, 100} {
			m := Meter{Pct: p, Label: "100%", Reset: "23h 59m"}
			v := View{Session: m, Week: m, Hover: true, HotX: true, Button: "Hide widget", Pace: "On pace", Updated: "Updated just now"}
			for _, c := range []*Canvas{Widget(s, &v), Flyout(s, &v), Tray(int(16*s), &v)} {
				solid := 0
				for i := 0; i < len(c.Pix); i += 4 {
					a := c.Pix[i+3]
					if c.Pix[i] > a || c.Pix[i+1] > a || c.Pix[i+2] > a {
						t.Fatal("pixel is not premultiplied")
					}
					if a > 80 {
						solid++
					}
				}
				if solid == 0 {
					t.Fatal("nothing drawn")
				}
			}
		}
	}
}

func TestLongestTextFits(t *testing.T) {
	const column = 115 - 57
	for _, s := range []string{"23h 59m", "6d 23h", "No data", "Session"} {
		if w := TextWidth(s, 9.5, false, .1); w > column-4 {
			t.Errorf("%q is %.1f wide", s, w)
		}
	}
	if w := TextWidth("100%", 16, true, -.3); w > column-4 {
		t.Errorf("percentage is %.1f wide", w)
	}
	bx, _, _, _ := FlyoutButton()
	for _, s := range []string{"On pace to hit limit 20:00", "Session limit reached"} {
		if w := TextWidth(s, 10.5, false, 0); Pad+16+w > bx-4 {
			t.Errorf("%q runs into the button", s)
		}
	}
}
