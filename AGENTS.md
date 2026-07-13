# go-training / anonet

## Cursor Cloud specific instructions

Anonymous social-network backend (Go microservices). Module: `anonet`.

### Toolchain

- Go `1.22+` (`gofmt`, `go vet` included).
- `protoc` + `protoc-gen-go` / `protoc-gen-go-grpc` needed only to regenerate stubs (`make proto`). Generated code under `gen/` is committed.

### Standard commands

| Action | Command |
|--------|---------|
| Deps | `go mod tidy` / `make deps` |
| Tests | `go test ./...` / `make test` |
| Lint | `go vet ./...` and `gofmt -l .` |
| Build all | `make build` |
| Run local stack | `make run` (gateway `:8080`) |

There is no GUI. Long-running processes are the six microservices started by `scripts/run-local.sh`.

### Architecture reminder

- Clients → **API Gateway** (Gin, REST/JSON)
- Gateway → services via **gRPC**
- `post` → **NATS** `anonet.post.created` → `feed` (optional; gateway also ingests directly)
