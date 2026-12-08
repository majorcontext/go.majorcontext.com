package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseModulesRejectsBadLines(t *testing.T) {
	for _, in := range []string{
		"",
		"motte",
		"motte https://github.com/a/b extra",
		"Motte https://github.com/a/b",
		"motte http://github.com/a/b",
		"motte https://user@github.com/a/b",
		"motte https://github.com/a/b\nmotte https://github.com/a/c",
	} {
		if _, err := parseModules(strings.NewReader(in)); err == nil {
			t.Errorf("parseModules(%q) = nil error", in)
		}
	}
}

// A subpackage lookup gets the 404 page, so it must name every module.
func TestEveryPageServesItsImport(t *testing.T) {
	f, err := os.Open("modules.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	mods, err := parseModules(f)
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if err := build(out, mods); err != nil {
		t.Fatal(err)
	}
	read := func(p string) string {
		b, err := os.ReadFile(filepath.Join(out, p))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	notFound := read("404.html")
	for _, m := range mods {
		tag := `<meta name="go-import" content="` + m.Import() + `">`
		if got := read(filepath.Join(m.Name, "index.html")); strings.Count(got, `name="go-import"`) != 1 || !strings.Contains(got, tag) {
			t.Errorf("%s/index.html lacks exactly %s", m.Name, tag)
		}
		if !strings.Contains(notFound, tag) {
			t.Errorf("404.html lacks %s", tag)
		}
	}
	if got := read("CNAME"); got != host+"\n" {
		t.Errorf("CNAME = %q", got)
	}
}
