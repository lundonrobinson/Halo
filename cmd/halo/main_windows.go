// Halo: a tiny always-on-top usage monitor for Claude, with a live tray icon.
package main

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"syscall"
	"time"

	"github.com/lundonrobinson/Halo/internal/core"
	"github.com/lundonrobinson/Halo/internal/draw"
)

// version is shown in the menu; keep it in step with halo.rc and the release tag.
const version = "1.0.0"

const (
	clsWidget = "HaloWidget"
	clsFlyout = "HaloFlyout"

	msgTray = 0x8001
	msgShow = 0x8002

	timerTick = 1
	timerAnim = 2
	timerTrim = 3

	usageURL = "https://claude.ai/settings/usage"
)

const (
	idToggle = iota + 1
	idUsage
	idConnect
	idAutostart
	idReset
	idQuit
)

type config struct {
	X, Y   int32
	Placed bool
	Hidden bool
}

var (
	widget, flyout   uintptr
	wScale, fScale   = 1.0, 1.0
	visible, flyOpen bool
	flyClosedAt      time.Time
	cfg              config
	state            core.State
	stateMod         time.Time
	settingsMod      time.Time
	linked           bool
	hover, hotX      bool
	hotBtn           bool
	curS, curW       float64 // percentages on screen, easing towards the real ones
	animating        bool
	menuOpen         bool
	lastWidget       draw.View
	lastTray         [2]float64
	trayTip          string
	trayIcon         uintptr
	taskbarCreated   uint32
	ticks            int
)

func cfgPath() string { return filepath.Join(core.Dir(), "widget.json") }

func saveCfg() {
	b, _ := json.Marshal(cfg)
	os.MkdirAll(core.Dir(), 0o700)
	core.WriteFile(cfgPath(), b)
}

func main() {
	runtime.LockOSThread()
	debug.SetGCPercent(25)
	pSetDpiContext.Call(^uintptr(3)) // per-monitor v2

	_, _, e := pCreateMutex.Call(0, 0, ptr(u16("HaloUsageWidget")))
	if e == syscall.ERROR_ALREADY_EXISTS {
		if h, _, _ := pFindWindow.Call(ptr(u16(clsWidget)), 0); h != 0 {
			pPostMessage.Call(h, msgShow, 0, 0)
		}
		return
	}
	if b, err := os.ReadFile(cfgPath()); err == nil {
		json.Unmarshal(b, &cfg)
	}
	os.MkdirAll(core.Dir(), 0o700)
	logCrashes()
	refreshCopies()
	startup := len(os.Args) > 1 && os.Args[1] == "--startup"
	darkMenus()

	inst, _, _ := pGetModuleHandle.Call(0)
	arrow, _, _ := pLoadCursor.Call(0, 32512)
	register := func(name string, proc any) {
		c := wndClassEx{WndProc: syscall.NewCallback(proc), Instance: inst, Cursor: arrow, ClassName: u16(name)}
		c.Size = 80
		pRegisterClassEx.Call(ptr(&c))
	}
	register(clsWidget, widgetProc)
	register(clsFlyout, flyoutProc)
	taskbarCreated = registerMessage("TaskbarCreated")

	const popup = 0x80000000
	const layered, tool, top, noActivate = 0x80000, 0x80, 0x8, 0x08000000
	widget, _, _ = pCreateWindowEx.Call(layered|tool|top|noActivate, ptr(u16(clsWidget)), ptr(u16("Halo")), popup, 0, 0, 1, 1, 0, 0, inst, 0)
	flyout, _, _ = pCreateWindowEx.Call(layered|tool|top, ptr(u16(clsFlyout)), ptr(u16("Halo usage")), popup, 0, 0, 1, 1, 0, 0, inst, 0)
	if widget == 0 || flyout == 0 {
		box("Halo could not create its window.", 0x10)
		return
	}

	refresh()
	curS, curW = targets()
	place()
	trayUpdate(true)
	setVisible(!(startup && cfg.Hidden))
	pSetTimer.Call(widget, timerTick, 2000, 0)
	pSetTimer.Call(widget, timerTrim, 3000, 0)

	var m msg
	for {
		r, _, _ := pGetMessage.Call(ptr(&m), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(ptr(&m))
		pDispatchMessage.Call(ptr(&m))
	}
}

// logCrashes keeps the details of a crash, which a windowed program would lose.
func logCrashes() {
	f, err := os.OpenFile(filepath.Join(core.Dir(), "crash.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err == nil {
		debug.SetCrashOutput(f, debug.CrashOptions{})
		f.Close()
	}
}

// refreshCopies updates the installed copies when a newer download is run.
func refreshCopies() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	src := filepath.Dir(exe)
	if strings.EqualFold(filepath.Clean(src), core.Dir()) {
		return
	}
	for _, name := range []string{"Halo.exe", core.BridgeExe} {
		to := filepath.Join(core.Dir(), name)
		old, err := os.ReadFile(to)
		if err != nil {
			continue // never installed
		}
		from := filepath.Join(src, name)
		if name == "Halo.exe" {
			from = exe
		}
		if b, err := os.ReadFile(from); err == nil && !bytes.Equal(b, old) {
			core.WriteFile(to, b)
		}
	}
}

func registerMessage(s string) uint32 {
	r, _, _ := pRegisterWindowMessage.Call(ptr(u16(s)))
	return uint32(r)
}

func box(text string, flags uintptr) uintptr {
	r, _, _ := pMessageBox.Call(0, ptr(u16(text)), ptr(u16("Halo")), flags|0x50000) // topmost, foreground
	return r
}

// darkMenus asks for menus that follow the Windows theme; harmless if unsupported.
func darkMenus() {
	ux := syscall.NewLazyDLL("uxtheme.dll")
	if ux.Load() != nil {
		return
	}
	if p, _, _ := pGetProcAddress.Call(ux.Handle(), 135); p != 0 {
		syscall.SyscallN(p, 1)
	}
}

func dpi(h uintptr) float64 {
	d, _, _ := pGetDpiForWindow.Call(h)
	if d == 0 {
		return 1
	}
	return float64(d) / 96
}

func workArea(mon uintptr) rect {
	mi := monitorInfo{Size: 40}
	pGetMonitorInfo.Call(mon, ptr(&mi))
	return mi.Work
}

// place restores the saved position, or picks the upper right just below
// where maximised windows keep their own buttons.
func place() {
	if cfg.Placed {
		r := rect{cfg.X + 30, cfg.Y + 20, cfg.X + 120, cfg.Y + 50}
		if mon, _, _ := pMonitorFromRect.Call(ptr(&r), 0); mon == 0 {
			cfg.Placed = false
		}
	}
	if !cfg.Placed {
		mon, _, _ := pMonitorFromPoint.Call(0, 1) // primary
		wa := workArea(mon)
		pSetWindowPos.Call(widget, 0, signed(wa.L), signed(wa.T), 0, 0, 0x15)
		wScale = dpi(widget)
		cfg.X = wa.R - int32((draw.WidgetW+12)*wScale)
		cfg.Y = wa.T + int32(44*wScale)
	}
	pSetWindowPos.Call(widget, 0, signed(cfg.X), signed(cfg.Y), 0, 0, 0x15)
	wScale = dpi(widget)
}

func setVisible(v bool) {
	visible = v
	if cfg.Hidden == v {
		cfg.Hidden = !v
		saveCfg()
	}
	if v {
		curS, curW = 0, 0
		paintWidget(true)
		pShowWindow.Call(widget, 4)
		raise()
		animate()
	} else {
		hover, hotX = false, false
		pShowWindow.Call(widget, 0)
	}
	if flyOpen {
		paintFlyout(nil)
	}
}

func raise() { pSetWindowPos.Call(widget, ^uintptr(0), 0, 0, 0, 0, 0x13) }

func modTime(p string) time.Time {
	if fi, err := os.Stat(p); err == nil {
		return fi.ModTime()
	}
	return time.Time{}
}

// refresh re-reads files only when they have changed on disk.
func refresh() {
	if m := modTime(core.StatePath()); !m.Equal(stateMod) {
		stateMod, state = m, core.ReadState()
	}
	if m := modTime(core.SettingsPath()); !m.Equal(settingsMod) || ticks == 0 {
		settingsMod, linked = m, core.Connected()
	}
	ticks++
}

func targets() (float64, float64) {
	n := time.Now()
	return state.Session.Pct(n), state.Week.Pct(n)
}

func view(long bool) draw.View {
	n := time.Now()
	v := draw.View{Hover: hover, HotX: hotX, HotButton: hotBtn}
	reset := (*core.Window).Left
	if long {
		reset = (*core.Window).ResetLong
	}
	v.Session = draw.Meter{Pct: curS, Label: core.Percent(curS), Reset: reset(state.Session, n)}
	v.Week = draw.Meter{Pct: curW, Label: core.Percent(curW), Reset: reset(state.Week, n)}
	switch {
	case !linked && state.Updated == 0:
		v.Title, v.Sub = "Not connected", "Click to set up"
	case state.Updated == 0:
		v.Title, v.Sub = "Connected", "Waiting for Claude"
		if long {
			v.Sub = "Chat in Claude Code"
		}
	}
	if long {
		v.Pace, v.Updated, v.Button = state.Pace(n), state.Age(n), "Show widget"
		if v.Updated == "" {
			v.Updated = "No readings yet"
		} else if !linked {
			v.Updated = "Disconnected"
		}
		if visible {
			v.Button = "Hide widget"
		}
	}
	return v
}

func present(h uintptr, c *draw.Canvas, pos *point) {
	screen, _, _ := pGetDC.Call(0)
	dc, _, _ := pCreateCompatibleDC.Call(screen)
	bmp := dib(dc, c.W, c.H, c.Pix)
	old, _, _ := pSelectObject.Call(dc, bmp)
	sz, src := size{int32(c.W), int32(c.H)}, point{}
	blend := uint32(255<<16 | 1<<24) // source-over, per-pixel alpha
	var p uintptr
	if pos != nil {
		p = ptr(pos)
	}
	pUpdateLayeredWindow.Call(h, screen, p, ptr(&sz), dc, ptr(&src), 0, ptr(&blend), 2)
	pSelectObject.Call(dc, old)
	pDeleteObject.Call(bmp)
	pDeleteDC.Call(dc)
	pReleaseDC.Call(0, screen)
	runtime.KeepAlive(pos)
}

func paintWidget(force bool) {
	v := view(false)
	if !force && v == lastWidget {
		return
	}
	lastWidget = v
	present(widget, draw.Widget(wScale, &v), nil)
}

func paintFlyout(pos *point) {
	v := view(true)
	present(flyout, draw.Flyout(fScale, &v), pos)
}

func animate() {
	if !animating {
		animating = true
		pSetTimer.Call(widget, timerAnim, 16, 0)
	}
}

func animStep() {
	s, w := targets()
	ease := func(c *float64, t float64) bool {
		*c += (t - *c) * .16
		if math.Abs(t-*c) < .3 {
			*c = t
			return true
		}
		return false
	}
	a, b := ease(&curS, s), ease(&curW, w)
	if a && b {
		animating = false
		pKillTimer.Call(widget, timerAnim)
		pSetTimer.Call(widget, timerTrim, 1500, 0)
	}
	if visible {
		paintWidget(false)
	}
	if flyOpen {
		paintFlyout(nil)
	}
}

func tick() {
	refresh()
	s, w := targets()
	switch {
	case visible || flyOpen:
		if s != curS || w != curW {
			animate()
		} else if visible {
			paintWidget(false)
		}
		if flyOpen && ticks%15 == 0 {
			paintFlyout(nil)
		}
	default:
		curS, curW = s, w
	}
	if visible && !menuOpen && !flyOpen && ticks%5 == 0 {
		raise()
	}
	trayUpdate(false)
}

// trim hands memory that was only needed for drawing back to Windows.
func trim() {
	pKillTimer.Call(widget, timerTrim)
	debug.FreeOSMemory()
	p, _, _ := pGetCurrentProcess.Call()
	pSetWorkingSet.Call(p, ^uintptr(0), ^uintptr(0))
}

func trayUpdate(add bool) {
	n := time.Now()
	s, w := targets()
	tip := "Halo: not connected"
	if state.Updated != 0 {
		tip = "Session " + core.Percent(s) + ", " + state.Session.Left(n) +
			"\nWeek " + core.Percent(w) + ", " + state.Week.Left(n)
	} else if linked {
		tip = "Halo: waiting for Claude Code"
	}
	if !add && tip == trayTip && lastTray == [2]float64{s, w} {
		return
	}
	trayTip, lastTray = tip, [2]float64{s, w}

	px, _, _ := pGetSystemMetrics.Call(49) // small icon width
	if px == 0 {
		px = 16
	}
	v := draw.View{Session: draw.Meter{Pct: s}, Week: draw.Meter{Pct: w}}
	c := draw.Tray(int(px), &v)
	// Icons want straight alpha.
	for i := 0; i < len(c.Pix); i += 4 {
		if a := int(c.Pix[i+3]); a > 0 {
			for j := i; j < i+3; j++ {
				c.Pix[j] = byte(min(255, int(c.Pix[j])*255/a))
			}
		}
	}
	color := dib(0, c.W, c.H, c.Pix)
	zeros := make([]byte, (c.W+15)/16*2*c.H)
	mask, _, _ := pCreateBitmap.Call(uintptr(c.W), uintptr(c.H), 1, 1, ptr(&zeros[0]))
	ii := iconInfo{Icon: 1, Mask: mask, Color: color}
	icon, _, _ := pCreateIconIndirect.Call(ptr(&ii))
	pDeleteObject.Call(color)
	pDeleteObject.Call(mask)

	d := notifyIcon{Hwnd: widget, ID: 1, Flags: 7, CbMsg: msgTray, Icon: icon}
	d.Size = 976
	t, _ := syscall.UTF16FromString(tip)
	copy(d.Tip[:127], t)
	ok := uintptr(0)
	if !add {
		ok, _, _ = pShellNotifyIcon.Call(1, ptr(&d))
	}
	if ok == 0 {
		if ok, _, _ = pShellNotifyIcon.Call(0, ptr(&d)); ok == 0 {
			trayTip = "" // taskbar not ready: try again next tick
		}
	}
	if trayIcon != 0 {
		pDestroyIcon.Call(trayIcon)
	}
	trayIcon = icon
}

func cursor() (p point) { pGetCursorPos.Call(ptr(&p)); return }

func packed(p point) uintptr { return uintptr(uint64(uint32(p.X)) | uint64(uint32(p.Y))<<32) }

// openFlyout shows the detail card centred on x, above or below the anchor.
func openFlyout(at rect) {
	if flyOpen {
		closeFlyout()
		return
	}
	if time.Since(flyClosedAt) < 400*time.Millisecond {
		return // this click is what just closed it
	}
	mid := point{(at.L + at.R) / 2, (at.T + at.B) / 2}
	mon, _, _ := pMonitorFromPoint.Call(packed(mid), 2)
	wa := workArea(mon)
	pSetWindowPos.Call(flyout, 0, signed(wa.L), signed(wa.T), 0, 0, 0x15)
	fScale = dpi(flyout)
	w, h := int32(draw.FlyoutW*fScale), int32(draw.FlyoutH*fScale)
	p := point{mid.X - w/2, at.B}
	if p.Y+h > wa.B {
		p.Y = at.T - h
	}
	p.X = max(wa.L, min(p.X, wa.R-w))
	p.Y = max(wa.T, min(p.Y, wa.B-h))
	if !visible {
		curS, curW = targets()
	}
	flyOpen, hotBtn = true, false
	paintFlyout(&p)
	pShowWindow.Call(flyout, 5)
	pSetForegroundWindow.Call(flyout)
}

func closeFlyout() {
	if flyOpen {
		flyOpen, flyClosedAt = false, time.Now()
		pShowWindow.Call(flyout, 0)
		pSetTimer.Call(widget, timerTrim, 1500, 0)
	}
}

func connect() {
	if linked {
		if err := core.Disconnect(); err != nil {
			box("Could not disconnect.\n\n"+err.Error(), 0x10)
		}
	} else {
		if box("Connect Halo to Claude Code?\n\n"+
			"This sets the status line in\n"+core.SettingsPath()+"\n\n"+
			"A backup is saved next to it. If you already have a status line, it keeps working. "+
			"Halo never reads your login and sends nothing online.", 0x41) != 1 {
			return
		}
		exe, _ := os.Executable()
		if err := core.Connect(filepath.Join(filepath.Dir(exe), core.BridgeExe)); err != nil {
			box(err.Error(), 0x10)
		}
	}
	linked = core.Connected()
	settingsMod = modTime(core.SettingsPath())
	if visible {
		paintWidget(true)
	}
	trayUpdate(false)
}

func toggleAutostart() {
	if autostart() {
		setAutostart("")
		return
	}
	// Run from a stable copy so moving the download does not break startup.
	exe, _ := os.Executable()
	dst := filepath.Join(core.Dir(), "Halo.exe")
	if !strings.EqualFold(filepath.Clean(exe), dst) {
		b, err := os.ReadFile(exe)
		if err == nil {
			os.MkdirAll(core.Dir(), 0o700)
			err = core.WriteFile(dst, b)
		}
		if err == nil {
			// The copy needs its bridge beside it, too.
			if b, e := os.ReadFile(filepath.Join(filepath.Dir(exe), core.BridgeExe)); e == nil {
				core.WriteFile(filepath.Join(core.Dir(), core.BridgeExe), b)
			}
		} else {
			dst = exe
		}
	}
	if !setAutostart(`"` + dst + `" --startup`) {
		box("Windows did not allow the startup entry.", 0x30)
	}
}

func menu() {
	m, _, _ := pCreatePopupMenu.Call()
	add := func(id uintptr, s string, on bool) {
		f := uintptr(0)
		if on {
			f = 8
		}
		pAppendMenu.Call(m, f, id, ptr(u16(s)))
	}
	pAppendMenu.Call(m, 1, 0, ptr(u16("Halo "+version))) // greyed title
	sep := func() { pAppendMenu.Call(m, 0x800, 0, 0) }
	sep()
	if visible {
		add(idToggle, "Hide widget", false)
	} else {
		add(idToggle, "Show widget", false)
	}
	add(idUsage, "Open usage page", false)
	sep()
	if linked {
		add(idConnect, "Disconnect from Claude Code", false)
	} else {
		add(idConnect, "Connect to Claude Code...", false)
	}
	add(idAutostart, "Start with Windows", autostart())
	add(idReset, "Reset position", false)
	sep()
	add(idQuit, "Quit", false)

	p := cursor()
	pSetForegroundWindow.Call(widget)
	menuOpen = true
	id, _, _ := pTrackPopupMenu.Call(m, 0x102, signed(p.X), signed(p.Y), 0, widget, 0)
	menuOpen = false
	pPostMessage.Call(widget, 0, 0, 0)
	pDestroyMenu.Call(m)
	switch id {
	case idToggle:
		setVisible(!visible)
	case idUsage:
		pShellExecute.Call(0, ptr(u16("open")), ptr(u16(usageURL)), 0, 0, 1)
	case idConnect:
		connect()
	case idAutostart:
		toggleAutostart()
	case idReset:
		cfg.Placed = false
		place()
		saveCfg()
		setVisible(true)
	case idQuit:
		d := notifyIcon{Hwnd: widget, ID: 1}
		d.Size = 976
		pShellNotifyIcon.Call(2, ptr(&d))
		pPostQuitMessage.Call(0)
	}
}

func xy(l uintptr, scale float64) (float64, float64) {
	return float64(int16(l)) / scale, float64(int16(l>>16)) / scale
}

func watchLeave(h uintptr) {
	t := trackMouse{Flags: 2, Hwnd: h}
	t.Size = 24
	pTrackMouseEvent.Call(ptr(&t))
}

func overX(x, y float64) bool {
	return x > draw.WidgetW-draw.Pad-draw.CloseBox-6 && y < draw.Pad+draw.CloseBox+4
}

func widgetProc(h uintptr, m uint32, w, l uintptr) uintptr {
	switch m {
	case 0x0113: // WM_TIMER
		switch w {
		case timerTick:
			tick()
		case timerAnim:
			animStep()
		case timerTrim:
			trim()
		}
		return 0
	case 0x0200: // WM_MOUSEMOVE
		x, y := xy(l, wScale)
		if !hover {
			hover = true
			watchLeave(h)
		}
		hotX = overX(x, y)
		paintWidget(false)
		return 0
	case 0x02A3: // WM_MOUSELEAVE
		hover, hotX = false, false
		if visible {
			paintWidget(false)
		}
		return 0
	case 0x0201: // WM_LBUTTONDOWN
		if x, y := xy(l, wScale); overX(x, y) {
			setVisible(false)
			return 0
		}
		var a, b rect
		pGetWindowRect.Call(h, ptr(&a))
		pReleaseCapture.Call()
		p := cursor()
		pSendMessage.Call(h, 0x00A1, 2, uintptr(uint32(uint16(p.X))|uint32(uint16(p.Y))<<16)) // let Windows drag it; returns on release
		pGetWindowRect.Call(h, ptr(&b))
		if a.L != b.L || a.T != b.T {
			settle(b)
		} else if !linked && state.Updated == 0 {
			connect()
		} else {
			openFlyout(b)
		}
		return 0
	case 0x0205, 0x00A5: // right button up
		menu()
		return 0
	case 0x0010: // WM_CLOSE: go to the tray instead
		setVisible(false)
		return 0
	case 0x02E0: // WM_DPICHANGED
		wScale = float64(w&0xffff) / 96
		if visible {
			paintWidget(true)
		}
		return 0
	case 0x007E: // WM_DISPLAYCHANGE
		place()
		if visible {
			paintWidget(true)
		}
		trayUpdate(false)
		return 0
	case msgShow:
		setVisible(true)
		return 0
	case msgTray:
		switch uint32(l) {
		case 0x0202: // left click
			p := cursor()
			g := int32(14 * dpi(widget))
			openFlyout(rect{p.X, p.Y - g, p.X, p.Y + g})
		case 0x0205:
			menu()
		}
		return 0
	}
	if m == taskbarCreated && m != 0 { // Explorer restarted
		trayUpdate(true)
		return 0
	}
	r, _, _ := pDefWindowProc.Call(h, uintptr(m), w, l)
	return r
}

// settle snaps to nearby screen edges and remembers the spot.
func settle(r rect) {
	mon, _, _ := pMonitorFromRect.Call(ptr(&r), 2)
	wa := workArea(mon)
	pad, near := int32(draw.Pad*wScale), int32(18*wScale)
	gap := int32(8 * wScale)
	snap := func(v, lo, hi int32) int32 {
		lo, hi = lo-pad+gap, hi+pad-gap
		if v < lo+near {
			return lo
		}
		if v > hi-near {
			return hi
		}
		return v
	}
	cfg.X = snap(r.L, wa.L, wa.R-(r.R-r.L))
	cfg.Y = snap(r.T, wa.T, wa.B-(r.B-r.T))
	cfg.Placed = true
	pSetWindowPos.Call(widget, 0, signed(cfg.X), signed(cfg.Y), 0, 0, 0x15)
	saveCfg()
}

func flyoutProc(h uintptr, m uint32, w, l uintptr) uintptr {
	inBtn := func() bool {
		x, y := xy(l, fScale)
		bx, by, bw, bh := draw.FlyoutButton()
		return x >= bx && x <= bx+bw && y >= by && y <= by+bh
	}
	switch m {
	case 0x0006: // WM_ACTIVATE
		if w&0xffff == 0 {
			closeFlyout()
		}
		return 0
	case 0x0100: // WM_KEYDOWN
		if w == 0x1B {
			closeFlyout()
		}
		return 0
	case 0x0010:
		closeFlyout()
		return 0
	case 0x0200:
		if b := inBtn(); b != hotBtn {
			hotBtn = b
			watchLeave(h)
			paintFlyout(nil)
		}
		return 0
	case 0x02A3:
		if hotBtn {
			hotBtn = false
			if flyOpen {
				paintFlyout(nil)
			}
		}
		return 0
	case 0x0202:
		if inBtn() {
			closeFlyout()
			setVisible(!visible)
		} else if !linked && state.Updated == 0 {
			closeFlyout()
			connect()
		}
		return 0
	}
	r, _, _ := pDefWindowProc.Call(h, uintptr(m), w, l)
	return r
}
