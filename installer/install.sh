#!/usr/bin/env bash
set -euo pipefail

# Ubuntu 24.04 LTS installation script for Ad Traffic Monitor.
# Run as root from the repository or extracted release directory.

if [[ $EUID -ne 0 ]]; then
  echo "Run as root (sudo $0)" >&2
  exit 1
fi

APP_DIR="/opt/ad-traffic-monitor"
ETC_DIR="/etc/ad-traffic-monitor"
BACKUP_DIR="/var/backups/ad-traffic-monitor"
SRC_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

echo "Installing OS packages..."
export DEBIAN_FRONTEND=noninteractive
apt-get update
apt-get install -y --no-install-recommends postgresql postgresql-client redis-server nginx certbot python3-certbot-nginx ca-certificates curl

if ! id -u atm >/dev/null 2>&1; then
  useradd --system --home-dir "$APP_DIR" --shell /usr/sbin/nologin atm
fi

mkdir -p "$APP_DIR/bin" "$APP_DIR/frontend/dist" "$APP_DIR/migrations" "$ETC_DIR" "$BACKUP_DIR"

if [[ -d "$SRC_DIR/bin" ]]; then
  cp "$SRC_DIR/bin/"* "$APP_DIR/bin/"
  cp -R "$SRC_DIR/frontend/dist/." "$APP_DIR/frontend/dist/"
  cp -R "$SRC_DIR/migrations/." "$APP_DIR/migrations/"
else
  echo "Building binaries from source..."
  (cd "$SRC_DIR/backend" && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$APP_DIR/bin/atm-api" ./cmd/api)
  (cd "$SRC_DIR/backend" && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$APP_DIR/bin/atm-worker" ./cmd/worker)
  (cd "$SRC_DIR/backend" && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$APP_DIR/bin/atm-admin" ./cmd/admin)
  (cd "$SRC_DIR/frontend" && npm ci && npm run build)
  cp -R "$SRC_DIR/frontend/dist/." "$APP_DIR/frontend/dist/"
  cp -R "$SRC_DIR/backend/migrations/." "$APP_DIR/migrations/"
fi

chmod 755 "$APP_DIR/bin/"*
chown -R root:atm "$APP_DIR"
chmod 750 "$APP_DIR"

if [[ ! -f "$ETC_DIR/env" ]]; then
  cp "$SRC_DIR/.env.example" "$ETC_DIR/env"
  chown root:atm "$ETC_DIR/env"
  chmod 640 "$ETC_DIR/env"
  echo "Created $ETC_DIR/env from template. Edit production secrets before starting services."
fi

cp "$SRC_DIR/deploy/systemd/atm-api.service" /etc/systemd/system/atm-api.service
cp "$SRC_DIR/deploy/systemd/atm-worker.service" /etc/systemd/system/atm-worker.service
systemctl daemon-reload

if [[ ! -f /etc/nginx/sites-available/ad-traffic-monitor.conf ]]; then
  cp "$SRC_DIR/deploy/nginx/ad-traffic-monitor.conf" /etc/nginx/sites-available/ad-traffic-monitor.conf
  ln -sf /etc/nginx/sites-available/ad-traffic-monitor.conf /etc/nginx/sites-enabled/ad-traffic-monitor.conf
fi

echo "Installation complete. Next steps:"
echo "1. Create PostgreSQL user/database and configure $ETC_DIR/env (APP_ENV=production, secrets, SMTP, TRON_API_KEY)."
echo "2. Run: set -a && source $ETC_DIR/env && set +a && $APP_DIR/bin/atm-admin migrate"
echo "3. Bootstrap admin: $APP_DIR/bin/atm-admin bootstrap --email admin@yourdomain.com --password '...' --name Admin"
echo "4. Update server_name and TLS paths in /etc/nginx/sites-available/ad-traffic-monitor.conf and run: nginx -t && systemctl reload nginx"
echo "5. Enable services: systemctl enable --now atm-api atm-worker"
