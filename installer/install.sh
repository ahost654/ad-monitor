#!/usr/bin/env bash
set -euo pipefail

# Turnkey production installer for Ad Traffic Monitor
# Target OS: Ubuntu 24.04 LTS (Recommended) or Ubuntu 22.04 LTS (linux/amd64)
#
# Example (non-interactive):
#   sudo ./installer/install.sh \
#     --domain monitor.example.com \
#     --admin-email admin@example.com \
#     --admin-password 'Use-A-Strong-Password-123' \
#     --smtp-host smtp.mailprovider.com \
#     --smtp-port 587 \
#     --smtp-user apikey \
#     --smtp-pass 'smtp-secret' \
#     --smtp-from noreply@example.com \
#     --tron-api-key 'your-trongrid-api-key' \
#     --enable-tls \
#     --configure-firewall

APP_DIR="/opt/ad-traffic-monitor"
ETC_DIR="/etc/ad-traffic-monitor"
BACKUP_DIR="/var/backups/ad-traffic-monitor"
SRC_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

DOMAIN=""
ADMIN_EMAIL=""
ADMIN_PASSWORD=""
ADMIN_NAME="Platform Admin"
SMTP_HOST=""
SMTP_PORT="587"
SMTP_USER=""
SMTP_PASS=""
SMTP_FROM=""
TRON_API_KEY=""
TREASURY_ADDRESS=""
ENABLE_TLS="false"
CONFIGURE_FIREWALL="false"
GO_VERSION="1.27.5"

usage() {
  cat <<EOF
Usage: sudo $0 [options]

Options:
  --domain <host>            Public domain name (e.g. monitor.example.com)
  --admin-email <email>      Initial administrator email (runs bootstrap if set with password)
  --admin-password <pass>    Initial administrator password (12+ chars, letters & numbers)
  --admin-name <name>        Initial administrator display name (default: "Platform Admin")
  --smtp-host <host>         Production SMTP server host
  --smtp-port <port>         Production SMTP port (default: 587)
  --smtp-user <user>         SMTP username
  --smtp-pass <pass>         SMTP password
  --smtp-from <email>        From address for transactional emails
  --tron-api-key <key>       TronGrid API key for TRC20 USDT verification
  --treasury-address <addr>  Optional watch-only TRON treasury address (T...)
  --enable-tls               Run Certbot to obtain Let's Encrypt HTTPS certificate for --domain
  --configure-firewall       Allow OpenSSH, 80/tcp, 443/tcp and enable UFW
  -h, --help                 Show this help message
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --domain) DOMAIN="$2"; shift 2 ;;
    --admin-email) ADMIN_EMAIL="$2"; shift 2 ;;
    --admin-password) ADMIN_PASSWORD="$2"; shift 2 ;;
    --admin-name) ADMIN_NAME="$2"; shift 2 ;;
    --smtp-host) SMTP_HOST="$2"; shift 2 ;;
    --smtp-port) SMTP_PORT="$2"; shift 2 ;;
    --smtp-user) SMTP_USER="$2"; shift 2 ;;
    --smtp-pass) SMTP_PASS="$2"; shift 2 ;;
    --smtp-from) SMTP_FROM="$2"; shift 2 ;;
    --tron-api-key) TRON_API_KEY="$2"; shift 2 ;;
    --treasury-address) TREASURY_ADDRESS="$2"; shift 2 ;;
    --enable-tls) ENABLE_TLS="true"; shift ;;
    --configure-firewall) CONFIGURE_FIREWALL="true"; shift ;;
    -h|--help) usage; exit 0 ;;
    *) echo "Unknown option: $1" >&2; usage; exit 2 ;;
  esac
done

if [[ $EUID -ne 0 ]]; then
  echo "Run as root: sudo $0" >&2
  exit 1
fi

ARCH="$(uname -m)"
if [[ "$ARCH" != "x86_64" && "$ARCH" != "amd64" ]]; then
  echo "Unsupported architecture: $ARCH (linux/amd64 x86_64 required)" >&2
  exit 1
fi

if [[ -f /etc/os-release ]]; then
  # shellcheck disable=SC1091
  source /etc/os-release
  if [[ "${ID:-}" != "ubuntu" ]]; then
    echo "Warning: This installer targets Ubuntu 24.04 LTS (detected ${PRETTY_NAME:-unknown})." >&2
  fi
fi

echo "==> Installing system dependencies..."
export DEBIAN_FRONTEND=noninteractive
apt-get update
apt-get install -y --no-install-recommends \
  postgresql postgresql-client redis-server nginx certbot python3-certbot-nginx \
  ufw curl ca-certificates tar openssl git gnupg

systemctl enable --now postgresql redis-server

# Ensure PostgreSQL and Redis only listen locally
if command -v redis-cli >/dev/null 2>&1; then
  sed -i 's/^bind .*/bind 127.0.0.1 ::1/' /etc/redis/redis.conf 2>/dev/null || true
  systemctl restart redis-server
fi

if ! id -u atm >/dev/null 2>&1; then
  useradd --system --home-dir "$APP_DIR" --shell /usr/sbin/nologin atm
fi

mkdir -p "$APP_DIR/bin" "$APP_DIR/frontend/dist" "$APP_DIR/migrations" "$APP_DIR/scripts" "$ETC_DIR" "$BACKUP_DIR"

# Install binaries & frontend either from release bundle or build from source
if [[ -d "$SRC_DIR/bin" && -d "$SRC_DIR/frontend/dist" ]]; then
  echo "==> Installing prebuilt release artifacts..."
  cp "$SRC_DIR/bin/"* "$APP_DIR/bin/"
  cp -R "$SRC_DIR/frontend/dist/." "$APP_DIR/frontend/dist/"
  cp -R "$SRC_DIR/migrations/." "$APP_DIR/migrations/"
else
  echo "==> Preparing Go $GO_VERSION and Node.js 24 LTS to build from source..."
  if ! command -v /usr/local/go/bin/go >/dev/null 2>&1 && ! command -v go >/dev/null 2>&1; then
    curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz" -o /tmp/go.tar.gz
    rm -rf /usr/local/go
    tar -C /usr/local -xzf /tmp/go.tar.gz
    rm -f /tmp/go.tar.gz
  fi
  export PATH="/usr/local/go/bin:$PATH"

  NODE_MAJOR="$(node -v 2>/dev/null | sed 's/^v\([0-9]*\).*/\1/' || echo 0)"
  if [[ "$NODE_MAJOR" -lt 24 ]]; then
    curl -fsSL https://deb.nodesource.com/setup_24.x | bash -
    apt-get install -y nodejs
  fi

  echo "==> Building Go backend binaries..."
  (
    cd "$SRC_DIR/backend"
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$APP_DIR/bin/atm-api" ./cmd/api
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$APP_DIR/bin/atm-worker" ./cmd/worker
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$APP_DIR/bin/atm-admin" ./cmd/admin
  )

  echo "==> Building frontend production bundle..."
  (
    cd "$SRC_DIR/frontend"
    npm ci
    npm run build
  )
  cp -R "$SRC_DIR/frontend/dist/." "$APP_DIR/frontend/dist/"
  cp -R "$SRC_DIR/backend/migrations/." "$APP_DIR/migrations/"
fi

cp "$SRC_DIR/scripts/backup.sh" "$APP_DIR/scripts/backup.sh"
cp "$SRC_DIR/scripts/restore.sh" "$APP_DIR/scripts/restore.sh"
chmod 755 "$APP_DIR" "$APP_DIR/bin/"* "$APP_DIR/scripts/"*.sh
chown -R root:atm "$APP_DIR"
chmod -R a+rX "$APP_DIR/frontend"
chmod 750 "$BACKUP_DIR"

# Database & environment setup
if [[ ! -f "$ETC_DIR/env" ]]; then
  echo "==> Creating PostgreSQL role/database and generating $ETC_DIR/env..."
  DB_PASS="$(openssl rand -hex 24)"
  SESSION_SECRET="$(openssl rand -hex 32)"
  ENCRYPTION_KEY="$(openssl rand -base64 32)"

  sudo -u postgres psql -v ON_ERROR_STOP=1 <<SQL
DO \$\$
BEGIN
  IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'atm') THEN
    CREATE ROLE atm LOGIN PASSWORD '${DB_PASS}';
  ELSE
    ALTER ROLE atm WITH PASSWORD '${DB_PASS}';
  END IF;
END
\$\$;
SQL

  if ! sudo -u postgres psql -tAc "SELECT 1 FROM pg_database WHERE datname = 'atm'" | grep -q 1; then
    sudo -u postgres createdb -O atm atm
  fi

  EFFECTIVE_DOMAIN="${DOMAIN:-localhost}"
  EFFECTIVE_URL="https://${EFFECTIVE_DOMAIN}"
  EFFECTIVE_FROM="${SMTP_FROM:-noreply@${EFFECTIVE_DOMAIN}}"

  cat >"$ETC_DIR/env" <<EOF
APP_ENV=production
APP_URL=${EFFECTIVE_URL}
API_PORT=8080
TRUSTED_PROXY=true

DATABASE_URL=postgres://atm:${DB_PASS}@127.0.0.1:5432/atm?sslmode=disable
REDIS_URL=redis://127.0.0.1:6379/0
MIGRATIONS_DIR=/opt/ad-traffic-monitor/migrations

SESSION_SECRET=${SESSION_SECRET}
ENCRYPTION_KEY=${ENCRYPTION_KEY}

SMTP_HOST=${SMTP_HOST}
SMTP_PORT=${SMTP_PORT}
SMTP_USERNAME=${SMTP_USER}
SMTP_PASSWORD=${SMTP_PASS}
SMTP_FROM=${EFFECTIVE_FROM}

PAYMENT_PROVIDER=tron
PAYMENT_NETWORK=tron
PAYMENT_CONFIRMATION_POLICY=19
WALLET_PROVIDER=watch
TREASURY_ADDRESS=${TREASURY_ADDRESS}
TRON_API_URL=https://api.trongrid.io
TRON_API_KEY=${TRON_API_KEY}
USDT_CONTRACT=TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t

CORS_ORIGINS=${EFFECTIVE_URL}
EOF
  chown root:atm "$ETC_DIR/env"
  chmod 640 "$ETC_DIR/env"
else
  echo "==> Existing $ETC_DIR/env found; preserving secrets."
fi

set -a
# shellcheck disable=SC1091
source "$ETC_DIR/env"
set +a

echo "==> Applying database migrations..."
"$APP_DIR/bin/atm-admin" migrate

if [[ -n "$ADMIN_EMAIL" && -n "$ADMIN_PASSWORD" ]]; then
  echo "==> Bootstrapping administrator account ($ADMIN_EMAIL)..."
  "$APP_DIR/bin/atm-admin" bootstrap --email "$ADMIN_EMAIL" --password "$ADMIN_PASSWORD" --name "$ADMIN_NAME" || true
fi

echo "==> Installing and enabling systemd services for boot..."
cp "$SRC_DIR/deploy/systemd/atm-api.service" /etc/systemd/system/atm-api.service
cp "$SRC_DIR/deploy/systemd/atm-worker.service" /etc/systemd/system/atm-worker.service
systemctl daemon-reload
systemctl enable atm-api atm-worker

echo "==> Configuring Nginx (frontend static service + API proxy)..."
NGINX_SITE="/etc/nginx/sites-available/ad-traffic-monitor.conf"
SERVER_NAME="${DOMAIN:-_}"
if [[ "$ENABLE_TLS" == "true" && -n "$DOMAIN" ]]; then
  mkdir -p /var/www/certbot
  # Serve ACME HTTP-01 challenge first, then issue certificate and switch to full hardened HTTPS config
  cat >"$NGINX_SITE" <<EOF
server {
    listen 80;
    listen [::]:80;
    server_name ${DOMAIN};
    location /.well-known/acme-challenge/ {
        root /var/www/certbot;
    }
    location / {
        return 200 'ACME ready';
        add_header Content-Type text/plain;
    }
}
EOF
  ln -sf "$NGINX_SITE" /etc/nginx/sites-enabled/ad-traffic-monitor.conf
  rm -f /etc/nginx/sites-enabled/default
  systemctl enable --now nginx
  nginx -t && systemctl reload nginx

  CERT_EMAIL="${ADMIN_EMAIL:-webmaster@${DOMAIN}}"
  certbot certonly --webroot -w /var/www/certbot -d "$DOMAIN" --non-interactive --agree-tos -m "$CERT_EMAIL"
  sed "s/example\.com/${DOMAIN}/g" "$SRC_DIR/deploy/nginx/ad-traffic-monitor.conf" >"$NGINX_SITE"
  nginx -t && systemctl reload nginx
  systemctl enable --now certbot.timer >/dev/null 2>&1 || true
elif [[ -n "$DOMAIN" && -f "/etc/letsencrypt/live/${DOMAIN}/fullchain.pem" ]]; then
  sed "s/example\.com/${DOMAIN}/g" "$SRC_DIR/deploy/nginx/ad-traffic-monitor.conf" >"$NGINX_SITE"
  ln -sf "$NGINX_SITE" /etc/nginx/sites-enabled/ad-traffic-monitor.conf
  rm -f /etc/nginx/sites-enabled/default
  systemctl enable --now nginx
  nginx -t && systemctl reload nginx
else
  # HTTP-only config when TLS is not yet provisioned (allows Nginx frontend service to boot cleanly)
  cat >"$NGINX_SITE" <<EOF
server {
    listen 80 default_server;
    listen [::]:80 default_server;
    server_name ${SERVER_NAME};

    root ${APP_DIR}/frontend/dist;
    index index.html;
    client_max_body_size 2m;

    add_header X-Content-Type-Options "nosniff" always;
    add_header X-Frame-Options "DENY" always;
    add_header Referrer-Policy "strict-origin-when-cross-origin" always;

    location /api/ {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 30s;
    }

    location /health/ {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
    }

    location /assets/ {
        expires 30d;
        add_header Cache-Control "public, immutable";
        try_files \$uri =404;
    }

    location / {
        try_files \$uri \$uri/ /index.html;
    }
}
EOF
  ln -sf "$NGINX_SITE" /etc/nginx/sites-enabled/ad-traffic-monitor.conf
  rm -f /etc/nginx/sites-enabled/default
  systemctl enable --now nginx
  nginx -t && systemctl reload nginx
fi

# Daily automated database backup at 02:15 UTC
cat >/etc/cron.d/ad-traffic-monitor-backup <<EOF
SHELL=/bin/bash
PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
15 2 * * * root $APP_DIR/scripts/backup.sh $BACKUP_DIR >> /var/log/atm-backup.log 2>&1
EOF
chmod 644 /etc/cron.d/ad-traffic-monitor-backup

if [[ "$CONFIGURE_FIREWALL" == "true" ]]; then
  echo "==> Configuring UFW firewall..."
  ufw allow OpenSSH
  ufw allow 80/tcp
  ufw allow 443/tcp
  ufw --force enable
fi

if [[ -n "${SMTP_HOST:-}" && -n "${TRON_API_KEY:-}" ]]; then
  echo "==> Starting atm-api and atm-worker..."
  systemctl enable --now atm-api atm-worker
  echo "==> Health check:"
  sleep 2
  curl -fsS http://127.0.0.1:8080/health/ready || true
  echo
else
  systemctl enable atm-api atm-worker
  echo
  echo "================================================================="
  echo "Installation prepared, services NOT started yet (missing secrets):"
  echo "1. Set SMTP_HOST, SMTP_USERNAME, SMTP_PASSWORD, SMTP_FROM, and TRON_API_KEY in $ETC_DIR/env"
  echo "2. Start services: sudo systemctl start atm-api atm-worker"
  echo "3. Bootstrap admin (if not done yet):"
  echo "   set -a && source $ETC_DIR/env && set +a"
  echo "   $APP_DIR/bin/atm-admin bootstrap --email admin@yourdomain.com --password '...' --name Admin"
  echo "4. Sign in, enable TOTP 2FA, import watch-only TRON addresses in Admin -> Wallets, and enable plans."
  echo "================================================================="
fi
