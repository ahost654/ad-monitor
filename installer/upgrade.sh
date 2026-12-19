#!/usr/bin/env bash
set -euo pipefail

# Zero-downtime-oriented upgrade script for Ubuntu 24.04 LTS.
# Backs up PostgreSQL, replaces binaries and frontend assets, runs migrations, and restarts services.

if [[ $EUID -ne 0 ]]; then
  echo "Run as root (sudo $0)" >&2
  exit 1
fi

APP_DIR="/opt/ad-traffic-monitor"
ETC_DIR="/etc/ad-traffic-monitor"
SRC_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

if [[ ! -f "$ETC_DIR/env" ]]; then
  echo "Missing $ETC_DIR/env. Run installer/install.sh first." >&2
  exit 1
fi

set -a
# shellcheck disable=SC1091
source "$ETC_DIR/env"
set +a

echo "Creating pre-upgrade backup..."
"$SRC_DIR/scripts/backup.sh"

export PATH="/usr/local/go/bin:$PATH"

echo "Stopping services..."
systemctl stop atm-worker atm-api

if [[ -d "$SRC_DIR/bin" && -d "$SRC_DIR/frontend/dist" ]]; then
  cp "$SRC_DIR/bin/"* "$APP_DIR/bin/"
  rm -rf "$APP_DIR/frontend/dist"
  mkdir -p "$APP_DIR/frontend/dist"
  cp -R "$SRC_DIR/frontend/dist/." "$APP_DIR/frontend/dist/"
  cp -R "$SRC_DIR/migrations/." "$APP_DIR/migrations/"
else
  (cd "$SRC_DIR/backend" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$APP_DIR/bin/atm-api" ./cmd/api)
  (cd "$SRC_DIR/backend" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$APP_DIR/bin/atm-worker" ./cmd/worker)
  (cd "$SRC_DIR/backend" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$APP_DIR/bin/atm-admin" ./cmd/admin)
  (cd "$SRC_DIR/frontend" && npm ci && npm run build)
  rm -rf "$APP_DIR/frontend/dist"
  mkdir -p "$APP_DIR/frontend/dist"
  cp -R "$SRC_DIR/frontend/dist/." "$APP_DIR/frontend/dist/"
  cp -R "$SRC_DIR/backend/migrations/." "$APP_DIR/migrations/"
fi

cp "$SRC_DIR/scripts/backup.sh" "$APP_DIR/scripts/backup.sh"
cp "$SRC_DIR/scripts/restore.sh" "$APP_DIR/scripts/restore.sh"
chmod 755 "$APP_DIR" "$APP_DIR/bin/"* "$APP_DIR/scripts/"*.sh
chown -R root:atm "$APP_DIR"
chmod -R a+rX "$APP_DIR/frontend"
ln -sf "$ETC_DIR/env" "$APP_DIR/.env"
"$APP_DIR/bin/atm-admin" migrate

cp "$SRC_DIR/deploy/systemd/atm-api.service" /etc/systemd/system/atm-api.service
cp "$SRC_DIR/deploy/systemd/atm-worker.service" /etc/systemd/system/atm-worker.service
systemctl daemon-reload
systemctl start atm-api atm-worke
systemctl reload nginx >/dev/null 2>&1 || true

echo "Upgrade complete. Verifying health..."
curl -fsS http://127.0.0.1:8080/health/ready
echo
