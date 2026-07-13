#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
export PATH="$PATH:$(go env GOPATH)/bin"

protoc \
  --proto_path="$ROOT/api/proto" \
  --go_out="$ROOT/gen" --go_opt=paths=source_relative \
  --go-grpc_out="$ROOT/gen" --go-grpc_opt=paths=source_relative \
  "$ROOT"/api/proto/identity/v1/identity.proto \
  "$ROOT"/api/proto/profile/v1/profile.proto \
  "$ROOT"/api/proto/post/v1/post.proto \
  "$ROOT"/api/proto/social/v1/social.proto \
  "$ROOT"/api/proto/feed/v1/feed.proto

echo "protobufs generated into gen/"
