// halo-bridge is what Claude Code runs as its status line. It saves your usage
// percentages for the widget, then prints your own status line (or a short one).
package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/lundonrobinson/Halo/internal/core"
)

func main() {
	in, _ := io.ReadAll(io.LimitReader(os.Stdin, 8<<20))
	s, _ := core.Ingest(in, time.Now())
	if prev := core.PreviousCommand(); prev != "" && !strings.Contains(prev, core.BridgeExe) {
		var c *exec.Cmd
		if os.Getenv("MSYSTEM") != "" || strings.Contains(os.Getenv("SHELL"), "bash") { // Claude Code is using Git Bash
			c = exec.Command("bash", "-c", prev)
		} else {
			c = exec.Command("powershell", "-NoProfile", "-Command", prev)
		}
		c.Stdin, c.Stdout, c.Stderr = bytes.NewReader(in), os.Stdout, os.Stderr
		quiet(c)
		if c.Run() != nil {
			os.Exit(1)
		}
		return
	}
	now := time.Now()
	var p []string
	if s.Session != nil {
		p = append(p, "5h "+core.Percent(s.Session.Pct(now)))
	}
	if s.Week != nil {
		p = append(p, "7d "+core.Percent(s.Week.Pct(now)))
	}
	fmt.Println(strings.Join(p, " · "))
}
