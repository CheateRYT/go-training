# Anonet — anonymous social network backend (Go microservices)

Modern 2026-style Go backend for an **anonymous** social network.

Clients (web / mobile) talk only to the **API Gateway** over REST/JSON.
Internal services talk over **gRPC + Protobuf**. Async fan-out uses **NATS**
(`post.created` → feed ingest). Stores are in-memory for local development
(swap for Postgres later via the same interfaces).

## Why an API Gateway?

Yes — you need one for a site or mobile app:

- single public entrypoint (`:8080`)
- auth / JWT checks in one place
- hides internal gRPC topology
- ready for rate limits, CORS, API versioning

Internal services stay private and are not exposed to browsers/apps.

## Architecture

```
  Web / Mobile
       │  REST/JSON + Bearer JWT
       ▼
 ┌─────────────┐
 │ API Gateway │  Gin
 └──────┬──────┘
        │ gRPC
   ┌────┼──────────────┬────────────┐
   ▼    ▼              ▼            ▼
identity profile      post        social
  :9001  :9002        :9003        :9004
                        │            │
                        │ NATS       │ gRPC
                        ▼            ▼
                      feed ◄─────────┘
                      :9005
```

| Service    | Port | Role |
|------------|------|------|
| gateway    | 8080 | REST BFF for web/mobile |
| identity   | 9001 | Anonymous identities, JWT, recovery codes |
| profile    | 9002 | Nickname / bio / avatar (no PII) |
| post       | 9003 | Posts + likes; publishes `anonet.post.created` |
| social     | 9004 | Follow graph |
| feed       | 9005 | Home + discover timelines |

**Frameworks / standards used**

- [Gin](https://github.com/gin-gonic/gin) — HTTP API Gateway (most popular Go web framework)
- [gRPC](https://grpc.io/) + Protobuf — sync service-to-service RPC
- [NATS](https://nats.io/) — lightweight event bus (very common in Go microservices)
- `log/slog` — structured logging
- JWT (HS256) — anonymous session tokens

## Quick start

```bash
# deps + codegen
make deps proto

# unit tests
make test

# run everything locally (needs NATS optional; services degrade without it)
make run
```

Gateway: `http://127.0.0.1:8080`

### Docker Compose

```bash
docker compose -f deployments/docker-compose.yml up --build
```

## Anonymous auth flow

1. `POST /v1/auth/anonymous` → `identity_id`, `access_token`, `refresh_token`, **`recovery_code`** (show once)
2. Client stores tokens + recovery code offline
3. `POST /v1/auth/recover` with recovery code restores the same identity (code rotates)
4. Protected routes: `Authorization: Bearer <access_token>`

No email, phone, or real name is collected.

## REST API (gateway)

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/v1/auth/anonymous` | — | Create anonymous identity |
| POST | `/v1/auth/recover` | — | Restore via recovery code |
| POST | `/v1/auth/refresh` | — | Rotate tokens |
| GET/PUT | `/v1/me/profile` | ✓ | Own profile |
| GET | `/v1/profiles/:id` | — | Public anonymous profile |
| POST | `/v1/posts` | ✓ | Create post |
| GET/DELETE | `/v1/posts/:id` | ✓ | Get / delete own post |
| POST/DELETE | `/v1/posts/:id/like` | ✓ | Like / unlike |
| GET | `/v1/posts/author/:id` | ✓ | Author timeline |
| POST/DELETE | `/v1/social/follow/:id` | ✓ | Follow / unfollow |
| GET | `/v1/social/following` | ✓ | Following list |
| GET | `/v1/social/followers` | ✓ | Followers list |
| GET | `/v1/feed/home` | ✓ | Following feed |
| GET | `/v1/feed/discover` | ✓ | Global discover |
| GET | `/healthz` | — | Liveness |

### Example

```bash
# register anonymously
curl -s -X POST localhost:8080/v1/auth/anonymous | jq

# set nickname
curl -s -X PUT localhost:8080/v1/me/profile \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"nickname":"shadow","bio":"no face"}' | jq

# publish
curl -s -X POST localhost:8080/v1/posts \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"body":"hello from the void"}' | jq

# discover
curl -s localhost:8080/v1/feed/discover -H "Authorization: Bearer $TOKEN" | jq
```

## Repo layout

```
api/proto/          Protobuf contracts
cmd/*/              Service entrypoints
internal/*/         Service implementations
pkg/                Shared auth, config, events, grpc helpers
gen/                Generated gRPC stubs (committed for easy builds)
deployments/        Docker Compose
scripts/            Codegen helpers
```

## Next steps (production)

- Replace in-memory stores with Postgres (+ Redis cache)
- Add comments / media / moderation / reports microservices
- Put Envoy or Traefik in front for TLS + rate limits
- Wire OpenTelemetry traces across gRPC + HTTP
