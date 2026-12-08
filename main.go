// Command gomc writes the static site that serves the go-import metadata of
// the go.majorcontext.com module paths.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const host = "go.majorcontext.com"

type module struct {
	Name string
	Repo string
}

func (m module) Path() string { return host + "/" + m.Name }

func (m module) Import() string { return m.Path() + " git " + m.Repo }

func (m module) Source() string {
	return fmt.Sprintf("%s %s %s/tree/main{/dir} %s/blob/main{/dir}/{file}#L{line}", m.Path(), m.Repo, m.Repo, m.Repo)
}

var validName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

func parseModules(r io.Reader) ([]module, error) {
	var mods []module
	seen := map[string]bool{}
	s := bufio.NewScanner(r)
	for n := 1; s.Scan(); n++ {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Fields(line)
		if len(f) != 2 {
			return nil, fmt.Errorf("line %d: want NAME REPO_URL", n)
		}
		if !validName.MatchString(f[0]) || seen[f[0]] {
			return nil, fmt.Errorf("line %d: invalid or repeated name %q", n, f[0])
		}
		u, err := url.Parse(f[1])
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
			return nil, fmt.Errorf("line %d: repo %q is not an https URL", n, f[1])
		}
		seen[f[0]] = true
		mods = append(mods, module{Name: f[0], Repo: strings.TrimSuffix(f[1], "/")})
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	if len(mods) == 0 {
		return nil, fmt.Errorf("no modules")
	}
	return mods, nil
}

var page = template.Must(template.New("page").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
{{range .Meta}}<meta name="go-import" content="{{.Import}}">
<meta name="go-source" content="{{.Source}}">
{{end}}{{with .Redirect}}<meta http-equiv="refresh" content="0; url={{.}}">
{{end}}<title>{{.Title}}</title>
</head>
<body>
{{if .Redirect}}<p><a href="{{.Redirect}}">{{.Redirect}}</a></p>
{{else}}<p>{{.Text}}</p>
<ul>
{{range .List}}<li><a href="{{.Repo}}">{{.Path}}</a></li>
{{end}}</ul>
{{end}}</body>
</html>
`))

type pageData struct {
	Title    string
	Text     string
	Redirect string
	Meta     []module
	List     []module
}

func write(path string, d pageData) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := page.Execute(f, d); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func build(out string, mods []module) error {
	for _, m := range mods {
		d := pageData{Title: m.Path(), Redirect: m.Repo, Meta: []module{m}}
		if err := write(filepath.Join(out, m.Name, "index.html"), d); err != nil {
			return err
		}
	}
	all := pageData{Title: host, Text: "Go modules of Major Context.", Meta: mods, List: mods}
	if err := write(filepath.Join(out, "index.html"), all); err != nil {
		return err
	}
	all.Text = "No such page. Go modules of Major Context:"
	if err := write(filepath.Join(out, "404.html"), all); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, "CNAME"), []byte(host+"\n"), 0o644)
}

func main() {
	list := flag.String("modules", "modules.txt", "file of NAME REPO_URL lines")
	out := flag.String("out", "public", "output directory")
	flag.Parse()
	f, err := os.Open(*list)
	if err != nil {
		log.Fatal(err)
	}
	mods, err := parseModules(f)
	f.Close()
	if err != nil {
		log.Fatalf("%s: %v", *list, err)
	}
	if err := build(*out, mods); err != nil {
		log.Fatal(err)
	}
}
