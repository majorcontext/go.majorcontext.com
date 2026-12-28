# go.majorcontext.com

This repository serves the Go import paths `go.majorcontext.com/NAME`. The `go` command asks `https://go.majorcontext.com/NAME?go-get=1` where a module lives. Each page answers with a `go-import` tag that names the repository.

`modules.txt` lists each module as `NAME REPO_URL`. To add a module, or to move one to another host, edit its line. A moved repository must keep every published tag at the same commit, because the Go checksum database holds the checksum of each published version.

`go run .` writes the site to `public`. The workflow `pages` tests it and deploys it to GitHub Pages on each push to `main`.

Every page, and the 404 page, carries the tags. The `go` command asks for the full package path, such as `go.majorcontext.com/motte/internal/x`, which only the 404 page answers.

## License

MIT.
