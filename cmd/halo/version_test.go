package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// The version lives in the code, the Windows resource and the changelog.
func TestVersionsAgree(t *testing.T) {
	read := func(p string) string {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	m := regexp.MustCompile(`const version = "([\d.]+)"`).FindStringSubmatch(read("main_windows.go"))
	if m == nil {
		t.Fatal("no version constant")
	}
	v := m[1]
	rc := read("halo.rc")
	if !strings.Contains(rc, `"FileVersion", "`+v+`"`) || !strings.Contains(rc, "FILEVERSION "+strings.ReplaceAll(v, ".", ",")+",0") {
		t.Error("halo.rc does not say", v)
	}
	if !strings.Contains(read("../../CHANGELOG.md"), "## "+v+" ") {
		t.Error("CHANGELOG.md has no entry for", v)
	}
}
