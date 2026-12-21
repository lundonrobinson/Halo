package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func setup(t *testing.T, settings string) string {
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	t.Setenv("LOCALAPPDATA", filepath.Join(h, "AppData/Local"))
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	if settings != "" {
		os.MkdirAll(ClaudeDir(), 0o700)
		os.WriteFile(SettingsPath(), []byte(settings), 0o600)
	}
	src := filepath.Join(h, "dl", BridgeExe)
	os.MkdirAll(filepath.Dir(src), 0o700)
	os.WriteFile(src, []byte("exe"), 0o700)
	return src
}

func canon(t *testing.T, s string) string {
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatal(err, s)
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func TestConnectRoundTrip(t *testing.T) {
	for _, in := range []string{"", "{}", `{"z":1.50,"a":{"k":"<&>"},"statusLine":{"type":"command","command":"foo \"x\"","padding":2},"m":[1,2]}`, "\xef\xbb\xbf{\"a\": 1}"} {
		src := setup(t, in)
		if Connected() {
			t.Fatal("connected early")
		}
		for i := 0; i < 2; i++ { // connecting twice must not lose the original
			if err := Connect(src); err != nil {
				t.Fatal(err)
			}
		}
		b, _ := os.ReadFile(SettingsPath())
		if !Connected() || !json.Valid(b) || !strings.Contains(string(b), `"~/AppData/Local/Halo/halo-bridge.exe"`) {
			t.Fatal(string(b))
		}
		if strings.Contains(in, "padding") {
			if !strings.Contains(string(b), `"padding": 2`) || PreviousCommand() != `foo "x"` || !strings.Contains(string(b), "1.50") {
				t.Fatal(string(b), PreviousCommand())
			}
		}
		if err := Disconnect(); err != nil {
			t.Fatal(err)
		}
		b, _ = os.ReadFile(SettingsPath())
		want := strings.TrimPrefix(in, "\xef\xbb\xbf")
		if want == "" {
			want = "{}"
		}
		if canon(t, string(b)) != canon(t, want) {
			t.Fatal(string(b))
		}
	}
}

func TestBrokenSettingsUntouched(t *testing.T) {
	in := "{ // comment\n \"a\": 1 }"
	src := setup(t, in)
	if Connect(src) == nil {
		t.Fatal("want error")
	}
	if b, _ := os.ReadFile(SettingsPath()); string(b) != in {
		t.Fatal("changed")
	}
}

func TestIngest(t *testing.T) {
	setup(t, "")
	now := time.Now()
	in := func(p, r float64) State {
		b, _ := json.Marshal(map[string]any{"rate_limits": map[string]any{"five_hour": map[string]any{"used_percentage": p, "resets_at": int64(r)}}})
		s, err := Ingest(b, now)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	r := float64(now.Add(150 * time.Minute).Unix())
	in(40, r)
	if s := in(30, r); s.Session.Used != 40 {
		t.Fatal("stale reading won")
	}
	if s := in(90, r-9000); s.Session.Used != 40 {
		t.Fatal("old window won")
	}
	s := in(60, r)
	if s.Week != nil || s.Session.Left(now) != "2h 30m" {
		t.Fatal(s, s.Session.Left(now))
	}
	if p := s.Pace(now); !strings.HasPrefix(p, "On pace to hit limit") {
		t.Fatal(p)
	}
	if p := (State{Session: &Window{20, r}}).Pace(now); p != "On pace for 40%" {
		t.Fatal(p)
	}
	if s.Session.Pct(now.Add(3*time.Hour)) != 0 {
		t.Fatal("should reset")
	}
	if s := in(5, r+18000); s.Session.Used != 5 {
		t.Fatal("new window ignored")
	}
	if _, err := Ingest([]byte(`{"model":{}}`), now); err != nil {
		t.Fatal(err)
	}
	if ReadState().Session.Used != 5 {
		t.Fatal("lost")
	}
}

func TestLinkedSettingsStayLinked(t *testing.T) {
	src := setup(t, "{}")
	real := filepath.Join(t.TempDir(), "settings.json")
	link := filepath.Join(ClaudeDir(), "settings.json")
	os.Remove(link)
	os.WriteFile(real, []byte("{}"), 0o600)
	if err := os.Symlink(real, link); err != nil {
		t.Skip("links not available:", err)
	}
	if err := Connect(src); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Lstat(link); fi.Mode()&os.ModeSymlink == 0 || !Connected() {
		t.Fatal("link was replaced")
	}
}
