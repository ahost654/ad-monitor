#!/usr/bin/env bash
set -euo pipefail

# Build production Linux binaries and frontend bundle.
# Usage: ./scripts/build-release.sh [output_dir]

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT_DIR="${1:-$ROOT_DIR/dist-release}"

rm -rf "$OUT_DIR"
mkdir -p "$OUT_DIR/bin" "$OUT_DIR/frontend" "$OUT_DIR/migrations" "$OUT_DIR/deploy" "$OUT_DIR/scripts"

echo "Building Go binaries for linux/amd64..."
(
  cd "$ROOT_DIR/backend"
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$OUT_DIR/bin/atm-api" ./cmd/api
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$OUT_DIR/bin/atm-worker" ./cmd/worker
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$OUT_DIR/bin/atm-admin" ./cmd/admin
)

echo "Building frontend production bundle..."
(
  cd "$ROOT_DIR/frontend"
  npm ci
  npm run build
)

cp -R "$ROOT_DIR/frontend/dist" "$OUT_DIR/frontend/dist"
cp -R "$ROOT_DIR/backend/migrations/." "$OUT_DIR/migrations/"
cp -R "$ROOT_DIR/deploy/." "$OUT_DIR/deploy/"
cp "$ROOT_DIR/scripts/backup.sh" "$ROOT_DIR/scripts/restore.sh" "$OUT_DIR/scripts/"
cp "$ROOT_DIR/.env.example" "$OUT_DIR/.env.example"

echo "Release bundle created at $OUT_DIR"
