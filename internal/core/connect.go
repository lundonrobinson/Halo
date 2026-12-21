package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const BridgeExe = "halo-bridge.exe"

func ClaudeDir() string {
	if d := os.Getenv("CLAUDE_CONFIG_DIR"); d != "" {
		return d
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".claude")
}

// SettingsPath follows links, so a settings file kept in a dotfiles folder stays linked.
func SettingsPath() string {
	p := filepath.Join(ClaudeDir(), "settings.json")
	if real, err := filepath.EvalSymlinks(p); err == nil {
		return real
	}
	return p
}

func previousPath() string { return filepath.Join(Dir(), "previous-statusline.json") }

// field is one key of a JSON object.
type field struct {
	key string
	val json.RawMessage
}

// parse keeps key order and every value's exact text, so edits touch only our key.
func parse(b []byte) ([]field, error) {
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	if len(bytes.TrimSpace(b)) == 0 {
		return nil, nil
	}
	d := json.NewDecoder(bytes.NewReader(b))
	t, err := d.Token()
	if err != nil {
		return nil, err
	}
	if t != json.Delim('{') {
		return nil, errors.New("not a JSON object")
	}
	var out []field
	for d.More() {
		k, err := d.Token()
		if err != nil {
			return nil, err
		}
		var v json.RawMessage
		if err := d.Decode(&v); err != nil {
			return nil, err
		}
		out = append(out, field{k.(string), v})
	}
	if _, err := d.Token(); err != nil {
		return nil, err
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, errors.New("unexpected text after the JSON object")
	}
	return out, nil
}

func quote(s string) []byte {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.Encode(s)
	return bytes.TrimSpace(b.Bytes())
}

func format(fs []field, pre string) []byte {
	if len(fs) == 0 {
		return []byte("{}")
	}
	var b bytes.Buffer
	b.WriteString("{\n")
	for i, f := range fs {
		b.WriteString(pre + "  ")
		b.Write(quote(f.key))
		b.WriteString(": ")
		b.Write(f.val)
		if i < len(fs)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString(pre + "}")
	return b.Bytes()
}

func get(fs []field, k string) json.RawMessage {
	for _, f := range fs {
		if f.key == k {
			return f.val
		}
	}
	return nil
}

func set(fs []field, k string, v json.RawMessage) []field {
	for i := range fs {
		if fs[i].key == k {
			fs[i].val = v
			return fs
		}
	}
	return append(fs, field{k, v})
}

func command(status json.RawMessage) string {
	var c struct{ Command string }
	json.Unmarshal(status, &c)
	return c.Command
}

func load() ([]field, error) {
	b, err := os.ReadFile(SettingsPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return parse(b)
}

func Connected() bool {
	fs, err := load()
	return err == nil && strings.Contains(command(get(fs, "statusLine")), BridgeExe)
}

// PreviousCommand is the status line that was there before Halo, if any.
func PreviousCommand() string {
	b, _ := os.ReadFile(previousPath())
	return command(b)
}

func bridgeCommand() string {
	p := filepath.ToSlash(filepath.Join(Dir(), BridgeExe))
	h, _ := os.UserHomeDir()
	if rest, ok := strings.CutPrefix(p, filepath.ToSlash(h)+"/"); ok {
		return "~/" + rest // no quoting trouble in Git Bash or PowerShell
	}
	return p
}

func copyFile(from, to string) error {
	b, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return WriteFile(to, b)
}

// Connect installs the bridge and points Claude Code's status line at it.
func Connect(bridgeSrc string) error {
	fs, err := load()
	if err != nil {
		return errors.New("Claude Code's settings.json could not be read, so nothing was changed.\n\n" + err.Error())
	}
	if err := os.MkdirAll(Dir(), 0o700); err != nil {
		return err
	}
	dst := filepath.Join(Dir(), BridgeExe)
	if !strings.EqualFold(filepath.Clean(bridgeSrc), dst) {
		if err := copyFile(bridgeSrc, dst); err != nil {
			return errors.New("Keep " + BridgeExe + " in the same folder as Halo.exe, then try again.\n\n" + err.Error())
		}
	}
	old := get(fs, "statusLine")
	if strings.Contains(command(old), BridgeExe) {
		return nil
	}
	os.Remove(previousPath())
	var st []field
	if old != nil {
		if err := WriteFile(previousPath(), old); err != nil {
			return err
		}
		if st, err = parse(old); err != nil {
			st = nil
		}
	}
	st = set(st, "type", json.RawMessage(`"command"`))
	st = set(st, "command", quote(bridgeCommand()))
	if err := os.MkdirAll(ClaudeDir(), 0o700); err != nil {
		return err
	}
	if _, err := os.Stat(SettingsPath()); err == nil {
		if err := copyFile(SettingsPath(), SettingsPath()+".halo-backup"); err != nil {
			return err
		}
	}
	return WriteFile(SettingsPath(), append(format(set(fs, "statusLine", format(st, "  ")), ""), '\n'))
}

// Disconnect puts the previous status line back.
func Disconnect() error {
	fs, err := load()
	if err != nil {
		return err
	}
	if !strings.Contains(command(get(fs, "statusLine")), BridgeExe) {
		return nil
	}
	if old, err := os.ReadFile(previousPath()); err == nil && json.Valid(old) {
		fs = set(fs, "statusLine", old)
	} else {
		for i := range fs {
			if fs[i].key == "statusLine" {
				fs = append(fs[:i], fs[i+1:]...)
				break
			}
		}
	}
	return WriteFile(SettingsPath(), append(format(fs, ""), '\n'))
}
