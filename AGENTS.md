# go-training

## Cursor Cloud specific instructions

This repository is a Go training project. As of this writing it is a bare skeleton:
the only tracked file (besides this one) is `README.md`, and there is **no `go.mod`**
or Go source yet. Keep the following in mind:

- **Toolchain**: Go is preinstalled (`go version` → `go1.22.2`). `gofmt` and `go vet`
  ship with the toolchain and are the baseline formatter/linter. `golangci-lint` is
  not installed; install it on demand only if the project later adopts it.
- **No module yet**: Standard commands like `go build ./...` / `go test ./...` only
  work once a `go.mod` exists. Initialize one with `go mod init <module-path>` when you
  add the first package. Until then there is nothing to build, test, or run.
- **Dependencies**: There are none. Once a `go.mod` is committed, dependency fetching
  is handled by `go mod download` (the startup update script runs this only when
  `go.mod` is present, so it is a safe no-op on the current empty repo).
- **Standard dev commands** (once code exists): `go run .` (run), `go build ./...`
  (build), `go test ./...` (test), `go vet ./...` + `gofmt -l .` (lint/format check).
  These are terminal-only; there is no GUI or long-running service to start.
