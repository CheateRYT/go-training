# go-training

A repository for practicing/learning Go. It currently contains no Go source code yet — new exercises/programs get added over time.

## Cursor Cloud specific instructions

- Go toolchain is preinstalled on the VM (`go1.22.2`, `linux/amd64`) at `/usr/bin/go`; `gofmt` is also available. `golangci-lint` is not installed — use `gofmt` and `go vet` for linting unless a project config later requires otherwise.
- There is no `go.mod` at the repo root yet. When you add Go code, initialize a module first (e.g. `go mod init <module-path>`) before `go build`/`go test` will work at the repo root. If dependencies are added later, run `go mod tidy` / `go mod download`.
- Standard commands once code/module exist:
  - Lint/format check: `gofmt -l .` (empty output = clean); `go vet ./...`
  - Build: `go build ./...`
  - Test: `go test ./...`
  - Run: `go run <package-or-file>`
- These commands run fully offline for stdlib-only programs; no external services are required.
