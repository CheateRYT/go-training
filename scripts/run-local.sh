#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

mkdir -p /tmp/anonet-logs
pids=()

cleanup() {
  echo "stopping services..."
  for pid in "${pids[@]:-}"; do
    kill "$pid" 2>/dev/null || true
  done
}
trap cleanup EXIT INT TERM

start() {
  local name="$1"; shift
  echo "starting $name..."
  "$@" >"/tmp/anonet-logs/$name.log" 2>&1 &
  pids+=($!)
}

export JWT_SECRET="${JWT_SECRET:-dev-anonet-secret-change-me}"
export NATS_URL="${NATS_URL:-nats://127.0.0.1:4222}"
export IDENTITY_GRPC_ADDR="127.0.0.1:9001"
export PROFILE_GRPC_ADDR="127.0.0.1:9002"
export POST_GRPC_ADDR="127.0.0.1:9003"
export SOCIAL_GRPC_ADDR="127.0.0.1:9004"
export FEED_GRPC_ADDR="127.0.0.1:9005"
export GATEWAY_HTTP_ADDR=":8080"

start identity env IDENTITY_LISTEN_ADDR=:9001 ./bin/identity
start profile env PROFILE_LISTEN_ADDR=:9002 ./bin/profile
start post env POST_LISTEN_ADDR=:9003 ./bin/post
start social env SOCIAL_LISTEN_ADDR=:9004 ./bin/social
sleep 0.4
start feed env FEED_LISTEN_ADDR=:9005 ./bin/feed
sleep 0.3
start gateway ./bin/gateway

echo "anonet up — gateway http://127.0.0.1:8080"
echo "logs in /tmp/anonet-logs/"
echo "press Ctrl+C to stop"

wait
