package main

import (
	"os/exec"
	"syscall"
)

func quiet(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }
