// Package core holds the usage data and the Claude Code hookup. No Windows calls.
package core

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"
)

type Window struct {
	Used   float64 `json:"used_percentage"`
	Resets float64 `json:"resets_at"` // unix seconds
}

type State struct {
	Session *Window `json:"five_hour,omitempty"`
	Week    *Window `json:"seven_day,omitempty"`
	Updated int64   `json:"updated"`
}

const (
	sessionLen = 5 * time.Hour
	weekLen    = 7 * 24 * time.Hour
)

func Dir() string {
	if d := os.Getenv("LOCALAPPDATA"); d != "" {
		return filepath.Join(d, "Halo")
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".halo")
}

func StatePath() string { return filepath.Join(Dir(), "usage.json") }

func ReadState() (s State) {
	b, err := os.ReadFile(StatePath())
	if err != nil || json.Unmarshal(b, &s) != nil {
		return State{}
	}
	return s
}

// WriteFile replaces a file in one step so readers never see half of it.
func WriteFile(path string, b []byte) error {
	tmp := fmt.Sprintf("%s.%d.tmp", path, os.Getpid())
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	var err error
	for i := 0; i < 5; i++ { // Windows refuses while a reader has it open
		if err = os.Rename(tmp, path); err == nil {
			return nil
		}
		time.Sleep(15 * time.Millisecond)
	}
	os.Remove(tmp)
	return err
}

// merge keeps the newest reading: idle sessions can replay old numbers.
func merge(old, in *Window) *Window {
	if in == nil {
		return old
	}
	if old == nil || in.Resets > old.Resets+600 {
		return in
	}
	if in.Resets < old.Resets-600 || in.Used < old.Used {
		return old
	}
	return in
}

// Ingest takes the JSON Claude Code hands to a status line and updates the state.
func Ingest(stdin []byte, now time.Time) (State, error) {
	var in struct {
		RateLimits *struct {
			Session *Window `json:"five_hour"`
			Week    *Window `json:"seven_day"`
		} `json:"rate_limits"`
	}
	s := ReadState()
	if err := json.Unmarshal(stdin, &in); err != nil {
		return s, err
	}
	if in.RateLimits == nil || (in.RateLimits.Session == nil && in.RateLimits.Week == nil) {
		return s, nil
	}
	s.Session = merge(s.Session, in.RateLimits.Session)
	s.Week = merge(s.Week, in.RateLimits.Week)
	s.Updated = now.Unix()
	b, _ := json.Marshal(s)
	os.MkdirAll(Dir(), 0o700)
	return s, WriteFile(StatePath(), b)
}

// Pct is the current percentage; a window whose reset has passed is empty again.
func (w *Window) Pct(now time.Time) float64 {
	if w == nil || float64(now.Unix()) >= w.Resets {
		return 0
	}
	return math.Max(0, math.Min(100, w.Used))
}

func Percent(v float64) string { return fmt.Sprintf("%.0f%%", v) }

// Left is a compact countdown such as "2h 14m".
func (w *Window) Left(now time.Time) string {
	if w == nil {
		return "No data"
	}
	m := int(math.Ceil((w.Resets - float64(now.Unix())) / 60))
	switch {
	case m <= 0:
		return "Reset"
	case m < 60:
		return fmt.Sprintf("%dm", m)
	case m < 24*60:
		return fmt.Sprintf("%dh %dm", m/60, m%60)
	}
	return fmt.Sprintf("%dd %dh", m/1440, m%1440/60)
}

func (w *Window) at() time.Time { return time.Unix(int64(w.Resets), 0) }

func (w *Window) ResetLong(now time.Time) string {
	if w == nil {
		return "No data yet"
	}
	if w.Left(now) == "Reset" {
		return "Window has reset"
	}
	if w.at().Sub(now) < 24*time.Hour {
		return "Resets in " + w.Left(now)
	}
	return "Resets " + w.at().Format("Mon 15:04")
}

// Pace projects the session window forward at its average rate so far.
func (s State) Pace(now time.Time) string {
	w := s.Session
	p := w.Pct(now)
	switch {
	case p >= 100:
		return "Session limit reached"
	case p == 0:
		return ""
	}
	gone := sessionLen - w.at().Sub(now)
	if gone < 15*time.Minute {
		return "" // too early to say
	}
	if end := p * float64(sessionLen) / float64(gone); end < 100 {
		return fmt.Sprintf("On pace for %.0f%%", end)
	}
	full := now.Add(time.Duration(float64(gone) * (100 - p) / p))
	return "On pace to hit limit " + full.Format("15:04")
}

func (s State) Age(now time.Time) string {
	if s.Updated == 0 {
		return ""
	}
	m := (now.Unix() - s.Updated) / 60
	switch {
	case m < 1:
		return "Updated just now"
	case m < 60:
		return fmt.Sprintf("Updated %dm ago", m)
	case m < 48*60:
		return fmt.Sprintf("Updated %dh ago", m/60)
	}
	return fmt.Sprintf("Updated %dd ago", m/1440)
}
