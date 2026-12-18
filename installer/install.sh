#!/usr/bin/env bash
set -euo pipefail

# Turnkey production installer for Ad Traffic Monito
# Target OS: Ubuntu 24.04 LTS (Recommended) or Ubuntu 22.04 LTS (linux/amd64)
#
# Interactive usage (prompts for any omitted production options):
#   sudo ./installer/install.sh
#
# Non-interactive usage with self-hosted Postfix (no-reply@domain):
#   sudo ./installer/install.sh \
#     --non-interactive \
#     --domain monitor.example.com \
#     --admin-email admin@example.com \
#     --admin-password 'Use-A-Strong-Password-123' \
#     --smtp-mode self \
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
ADMIN_NAME_SET="false"
SMTP_MODE=""
SMTP_HOST=""
SMTP_PORT="587"
SMTP_USER=""
SMTP_PASS=""
SMTP_FROM=""
TRON_API_KEY=""
TREASURY_ADDRESS=""
WALLET_ADDRESSES=""
ENABLE_TLS="false"
ENABLE_TLS_SET="false"
CONFIGURE_FIREWALL="false"
CONFIGURE_FIREWALL_SET="false"
NON_INTERACTIVE="false"
GO_VERSION="1.27.5"

usage() {
  cat <<EOF
Usage: sudo $0 [options]

Options:
  --domain <host>              Public domain name (e.g. monitor.example.com)
  --admin-email <email>        Initial administrator email (bootstraps admin if password set)
  --admin-password <pass>      Initial administrator password (12+ chars, letters & numbers)
  --admin-name <name>          Initial administrator display name (default: "Platform Admin")
  --smtp-mode <self|external>  "self" installs local Postfix+OpenDKIM (no-reply@domain); "external" uses SMTP relay
  --smtp-host <host>           External SMTP server host (implies --smtp-mode external)
  --smtp-port <port>           SMTP server port (default: 587 for external, 25 for self)
  --smtp-user <user>           SMTP username (external relay)
  --smtp-pass <pass>           SMTP password (external relay)
  --smtp-from <email>          From address (default: no-reply@<domain>)
  --tron-api-key <key>         TronGrid API key for TRC20 USDT verification
  --treasury-address <addr>    Optional watch-only TRON treasury address (T...)
  --wallet-addresses <csv>     Optional comma-separated watch-only TRON deposit addresses to import
  --enable-tls                 Obtain and auto-renew Let's Encrypt HTTPS certificate for --domain
  --configure-firewall         Allow OpenSSH, 80/tcp, 443/tcp and enable UFW
  --non-interactive            Do not prompt for missing options (use CLI flags/defaults)
  -h, --help                   Show this help message
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --domain) DOMAIN="$2"; shift 2 ;;
    --admin-email) ADMIN_EMAIL="$2"; shift 2 ;;
    --admin-password) ADMIN_PASSWORD="$2"; shift 2 ;;
    --admin-name) ADMIN_NAME="$2"; ADMIN_NAME_SET="true"; shift 2 ;;
    --smtp-mode) SMTP_MODE="$2"; shift 2 ;;
    --smtp-host) SMTP_HOST="$2"; shift 2 ;;
    --smtp-port) SMTP_PORT="$2"; shift 2 ;;
    --smtp-user) SMTP_USER="$2"; shift 2 ;;
    --smtp-pass) SMTP_PASS="$2"; shift 2 ;;
    --smtp-from) SMTP_FROM="$2"; shift 2 ;;
    --tron-api-key) TRON_API_KEY="$2"; shift 2 ;;
    --treasury-address) TREASURY_ADDRESS="$2"; shift 2 ;;
    --wallet-addresses) WALLET_ADDRESSES="$2"; shift 2 ;;
    --enable-tls) ENABLE_TLS="true"; ENABLE_TLS_SET="true"; shift ;;
    --configure-firewall) CONFIGURE_FIREWALL="true"; CONFIGURE_FIREWALL_SET="true"; shift ;;
    --non-interactive) NON_INTERACTIVE="true"; shift ;;
    -h|--help) usage; exit 0 ;;
    *) echo "Unknown option: $1" >&2; usage; exit 2 ;;
  esac
done

if [[ -n "$SMTP_HOST" && -z "$SMTP_MODE" ]]; then
  if [[ "$SMTP_HOST" == "127.0.0.1" && "$SMTP_PORT" == "25" && -z "$SMTP_USER" ]]; then
    SMTP_MODE="self"
  else
    SMTP_MODE="external"
  fi
fi

if [[ -n "$SMTP_MODE" && "$SMTP_MODE" != "self" && "$SMTP_MODE" != "external" ]]; then
  echo "Invalid --smtp-mode: $SMTP_MODE (expected 'self' or 'external')" >&2
  exit 2
fi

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

prompt_value() {
  local var_name="$1"
  local prompt_text="$2"
  local default_val="${3:-}"
  local input=""
  if [[ -n "$default_val" ]]; then
    read -r -p "${prompt_text} [${default_val}]: " input
    input="${input:-$default_val}"
  else
    read -r -p "${prompt_text}: " input
  fi
  printf -v "$var_name" '%s' "$input"
}

prompt_yes_no() {
  local var_name="$1"
  local prompt_text="$2"
  local default_ans="${3:-y}"
  local suffix="[Y/n]"
  if [[ "$default_ans" == "n" ]]; then
    suffix="[y/N]"
  fi
  local input=""
  read -r -p "${prompt_text} ${suffix}: " input
  input="${input:-$default_ans}"
  if [[ "$input" =~ ^[Yy]$ ]]; then
    printf -v "$var_name" '%s' "true"
  else
    printf -v "$var_name" '%s' "false"
  fi
}

prompt_password() {
  local var_name="$1"
  local prompt_text="$2"
  local pass1=""
  local pass2=""
  while true; do
    read -r -s -p "${prompt_text}: " pass1
    echo
    if [[ -z "$pass1" ]]; then
      echo "Password cannot be empty." >&2
      continue
    fi
    if [[ ${#pass1} -lt 12 ]]; then
      echo "Password must be at least 12 characters." >&2
      continue
    fi
    read -r -s -p "Confirm ${prompt_text}: " pass2
    echo
    if [[ "$pass1" != "$pass2" ]]; then
      echo "Passwords did not match. Try again." >&2
      continue
    fi
    printf -v "$var_name" '%s' "$pass1"
    break
  done
}

# Interactive configuration wizard when TTY is available and not disabled
if [[ -t 0 && "$NON_INTERACTIVE" != "true" && ! -f "$ETC_DIR/env" ]]; then
  echo
  echo "================================================================="
  echo "  Ad Traffic Monitor — Turnkey Production Installer"
  echo "  Leave optional fields empty if not applicable."
  echo "  Database, Redis, SESSION_SECRET & ENCRYPTION_KEY are auto-generated."
  echo "================================================================="
  echo

  if [[ -z "$DOMAIN" ]]; then
    prompt_value DOMAIN "Production domain (e.g. monitor.example.com, blank for localhost)" ""
  fi

  if [[ "$ENABLE_TLS_SET" != "true" && -n "$DOMAIN" && "$DOMAIN" != "localhost" ]]; then
    prompt_yes_no ENABLE_TLS "Obtain & auto-renew Let's Encrypt HTTPS certificate for ${DOMAIN}?" "y"
  fi

  if [[ -z "$ADMIN_EMAIL" ]]; then
    default_admin_email=""
    if [[ -n "$DOMAIN" && "$DOMAIN" != "localhost" ]]; then
      default_admin_email="admin@${DOMAIN}"
    fi
    while [[ -z "$ADMIN_EMAIL" ]]; do
      prompt_value ADMIN_EMAIL "Initial administrator email" "$default_admin_email"
    done
  fi

  if [[ "$ADMIN_NAME_SET" != "true" ]]; then
    prompt_value ADMIN_NAME "Administrator display name" "$ADMIN_NAME"
  fi

  if [[ -z "$ADMIN_PASSWORD" ]]; then
    prompt_password ADMIN_PASSWORD "Administrator password (12+ chars, letters & numbers)"
  fi

  if [[ -z "$SMTP_MODE" ]]; then
    echo
    echo "Transactional Email (SMTP) Setup:"
    echo "  1) Self-hosted Postfix + OpenDKIM on this server (sends from no-reply@${DOMAIN:-localhost}; needs outbound TCP/25)"
    echo "  2) External SMTP relay (Resend, Postmark, SendGrid, AWS SES, Mailgun, etc.)"
    smtp_choice=""
    read -r -p "Choose SMTP mode [1]: " smtp_choice
    smtp_choice="${smtp_choice:-1}"
    if [[ "$smtp_choice" == "2" ]]; then
      SMTP_MODE="external"
    else
      SMTP_MODE="self"
    fi
  fi

  if [[ "$SMTP_MODE" == "self" ]]; then
    SMTP_HOST="127.0.0.1"
    SMTP_PORT="25"
    SMTP_USER=""
    SMTP_PASS=""
    default_from="no-reply@${DOMAIN:-localhost}"
    if [[ -z "$SMTP_FROM" ]]; then
      prompt_value SMTP_FROM "Sender email address" "$default_from"
    fi
  else
    if [[ -z "$SMTP_HOST" ]]; then
      while [[ -z "$SMTP_HOST" ]]; do
        prompt_value SMTP_HOST "External SMTP host (e.g. smtp.resend.com)" ""
      done
    fi
    prompt_value SMTP_PORT "External SMTP port" "$SMTP_PORT"
    if [[ -z "$SMTP_USER" ]]; then
      prompt_value SMTP_USER "External SMTP username" ""
    fi
    if [[ -n "$SMTP_USER" && -z "$SMTP_PASS" ]]; then
      read -r -s -p "External SMTP password / API key: " SMTP_PASS
      echo
    fi
    default_from="no-reply@${DOMAIN:-localhost}"
    if [[ -z "$SMTP_FROM" ]]; then
      prompt_value SMTP_FROM "Sender email address" "$default_from"
    fi
  fi

  if [[ -z "$TRON_API_KEY" ]]; then
    echo
    while [[ -z "$TRON_API_KEY" ]]; do
      prompt_value TRON_API_KEY "TronGrid API key (for live USDT TRC20 verification)" ""
    done
  fi

  if [[ -z "$TREASURY_ADDRESS" ]]; then
    prompt_value TREASURY_ADDRESS "Watch-only TRON treasury address (optional, T...)" ""
  fi

  if [[ -z "$WALLET_ADDRESSES" ]]; then
    prompt_value WALLET_ADDRESSES "Initial watch-only TRON deposit addresses (comma-separated, optional)" ""
  fi

  if [[ "$CONFIGURE_FIREWALL_SET" != "true" ]]; then
    prompt_yes_no CONFIGURE_FIREWALL "Configure UFW firewall (allow OpenSSH, 80/tcp, 443/tcp)?" "y"
  fi
fi

# Resolve defaults for SMTP if self-hosted was requested via CLI flag
EFFECTIVE_DOMAIN="${DOMAIN:-localhost}"
if [[ "$SMTP_MODE" == "self" ]]; then
  SMTP_HOST="127.0.0.1"
  SMTP_PORT="25"
  SMTP_USER=""
  SMTP_PASS=""
  SMTP_FROM="${SMTP_FROM:-no-reply@${EFFECTIVE_DOMAIN}}"
else
  SMTP_FROM="${SMTP_FROM:-no-reply@${EFFECTIVE_DOMAIN}}"
fi

echo "==> Installing system dependencies..."
export DEBIAN_FRONTEND=noninteractive
apt-get update
apt-get install -y --no-install-recommends \
  postgresql postgresql-client redis-server nginx certbot python3-certbot-nginx \
  ufw curl ca-certificates tar openssl git gnupg

systemctl enable --now postgresql redis-server

# Ensure Redis only listens locally
if command -v redis-cli >/dev/null 2>&1; then
  sed -i 's/^bind .*/bind 127.0.0.1 ::1/' /etc/redis/redis.conf 2>/dev/null || true
  systemctl restart redis-server
fi

# Optional self-hosted send-only Postfix + OpenDKIM setup
DKIM_DNS_RECORD=""
if [[ "$SMTP_MODE" == "self" ]]; then
  echo "==> Installing and configuring self-hosted Postfix SMTP (${SMTP_FROM})..."
  echo "postfix postfix/main_mailer_type string 'Internet Site'" | debconf-set-selections
  echo "postfix postfix/mailname string ${EFFECTIVE_DOMAIN}" | debconf-set-selections
  apt-get install -y --no-install-recommends postfix opendkim opendkim-tools

  echo "${EFFECTIVE_DOMAIN}" >/etc/mailname
  postconf -e "myhostname = ${EFFECTIVE_DOMAIN}"
  postconf -e "mydomain = ${EFFECTIVE_DOMAIN}"
  postconf -e "myorigin = /etc/mailname"
  postconf -e "inet_interfaces = loopback-only"
  postconf -e "inet_protocols = ipv4"
  postconf -e "mydestination = localhost"
  postconf -e "relayhost ="
  postconf -e "smtp_tls_security_level = may"
  postconf -e "smtp_tls_CAfile = /etc/ssl/certs/ca-certificates.crt"
  postconf -e "smtpd_banner = \$myhostname ESMTP"

  if [[ -n "$DOMAIN" && "$DOMAIN" != "localhost" ]]; then
    echo "==> Generating 2048-bit OpenDKIM key for ${DOMAIN} (selector: atm)..."
    mkdir -p "/etc/opendkim/keys/${DOMAIN}"
    if [[ ! -f "/etc/opendkim/keys/${DOMAIN}/atm.private" ]]; then
      opendkim-genkey -b 2048 -d "${DOMAIN}" -D "/etc/opendkim/keys/${DOMAIN}" -s atm
    fi
    cat >/etc/opendkim/trusted.hosts <<EOF
127.0.0.1
localhost
::1
${DOMAIN}
*.${DOMAIN}
EOF
    cat >/etc/opendkim/key.table <<EOF
atm._domainkey.${DOMAIN} ${DOMAIN}:atm:/etc/opendkim/keys/${DOMAIN}/atm.private
EOF
    cat >/etc/opendkim/signing.table <<EOF
*@${DOMAIN} atm._domainkey.${DOMAIN}
EOF
    cat >/etc/opendkim.conf <<EOF
Syslog                  yes
SyslogSuccess           yes
LogWhy                  yes
Canonicalization        relaxed/simple
Mode                    sv
SubDomains              no
AutoRestart             yes
AutoRestartRate         10/1h
Background              yes
DNSTimeout              5
SignatureAlgorithm      rsa-sha256
UserID                  opendkim
UMask                   007
Socket                  inet:8891@127.0.0.1
PidFile                 /run/opendkim/opendkim.pid
OversignHeaders         From
TrustAnchorFile         /usr/share/dns/root.key
KeyTable                refile:/etc/opendkim/key.table
SigningTable            refile:/etc/opendkim/signing.table
ExternalIgnoreList      /etc/opendkim/trusted.hosts
InternalHosts           /etc/opendkim/trusted.hosts
EOF
    mkdir -p /run/opendkim
    chown -R opendkim:opendkim /etc/opendkim /run/opendkim
    chmod 700 "/etc/opendkim/keys/${DOMAIN}"
    chmod 600 "/etc/opendkim/keys/${DOMAIN}/atm.private"

    postconf -e "milter_default_action = accept"
    postconf -e "milter_protocol = 6"
    postconf -e "smtpd_milters = inet:127.0.0.1:8891"
    postconf -e "non_smtpd_milters = inet:127.0.0.1:8891"

    systemctl enable --now opendkim
    systemctl restart opendkim

    if [[ -f "/etc/opendkim/keys/${DOMAIN}/atm.txt" ]]; then
      DKIM_DNS_RECORD="$(tr -d '\n\r' <"/etc/opendkim/keys/${DOMAIN}/atm.txt" | sed -n 's/.*(\(.*\)).*/\1/p' | sed 's/"[[:space:]]*"//g; s/^[[:space:]]*"//; s/"[[:space:]]*$//')"
    fi
  fi

  systemctl enable --now postfix
  systemctl restart postfix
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

  EFFECTIVE_URL="https://${EFFECTIVE_DOMAIN}"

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
SMTP_FROM=${SMTP_FROM}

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

ln -sf "$ETC_DIR/env" "$APP_DIR/.env"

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

if [[ -n "${WALLET_ADDRESSES:-}" ]]; then
  echo "==> Importing initial watch-only TRON deposit addresses..."
  "$APP_DIR/bin/atm-admin" import-wallets --addresses "$WALLET_ADDRESSES" || true
fi

echo "==> Installing and enabling systemd services for boot..."
cp "$SRC_DIR/deploy/systemd/atm-api.service" /etc/systemd/system/atm-api.service
cp "$SRC_DIR/deploy/systemd/atm-worker.service" /etc/systemd/system/atm-worker.service
systemctl daemon-reload
systemctl enable atm-api atm-worker

echo "==> Configuring Nginx (frontend static service + API proxy)..."
NGINX_SITE="/etc/nginx/sites-available/ad-traffic-monitor.conf"
SERVER_NAME="${DOMAIN:-_}"
HAS_TLS="false"

write_http_nginx_config() {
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
}

if [[ "$ENABLE_TLS" == "true" && -n "$DOMAIN" && "$DOMAIN" != "localhost" ]]; then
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
  if certbot certonly --webroot -w /var/www/certbot -d "$DOMAIN" --non-interactive --agree-tos -m "$CERT_EMAIL"; then
    sed "s/example\.com/${DOMAIN}/g" "$SRC_DIR/deploy/nginx/ad-traffic-monitor.conf" >"$NGINX_SITE"
    nginx -t && systemctl reload nginx
    systemctl enable --now certbot.timer >/dev/null 2>&1 || true
    HAS_TLS="true"
  else
    echo "Warning: Certbot TLS issuance failed (check that DNS A record points to this server). Falling back to HTTP-only Nginx." >&2
    write_http_nginx_config
  fi
elif [[ -n "$DOMAIN" && -f "/etc/letsencrypt/live/${DOMAIN}/fullchain.pem" ]]; then
  sed "s/example\.com/${DOMAIN}/g" "$SRC_DIR/deploy/nginx/ad-traffic-monitor.conf" >"$NGINX_SITE"
  ln -sf "$NGINX_SITE" /etc/nginx/sites-enabled/ad-traffic-monitor.conf
  rm -f /etc/nginx/sites-enabled/default
  systemctl enable --now nginx
  nginx -t && systemctl reload nginx
  HAS_TLS="true"
else
  write_http_nginx_config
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

SERVICES_STARTED="false"
if [[ -n "${SMTP_HOST:-}" && -n "${TRON_API_KEY:-}" ]]; then
  echo "==> Starting atm-api and atm-worker..."
  systemctl enable --now atm-api atm-worker
  SERVICES_STARTED="true"
  echo "==> Health check:"
  sleep 2
  curl -fsS http://127.0.0.1:8080/health/ready || true
  echo
else
  systemctl enable atm-api atm-worker
fi

SERVER_IP="$(curl -fsS -4 --max-time 3 https://ifconfig.me 2>/dev/null || hostname -I | awk '{print $1}')"
DISPLAY_HOST="${DOMAIN:-${SERVER_IP:-localhost}}"
if [[ "$HAS_TLS" == "true" ]]; then
  BASE_URL="https://${DISPLAY_HOST}"
else
  BASE_URL="http://${DISPLAY_HOST}"
fi

echo
echo "================================================================="
echo "  Ad Traffic Monitor Installation Summary"
echo "================================================================="
echo
echo "Links:"
echo "  Landing Page       : ${BASE_URL}/"
echo "  Customer Dashboard : ${BASE_URL}/app"
echo "  Admin Login        : ${BASE_URL}/login  (redirects to ${BASE_URL}/admin)"
echo "  Admin Dashboard    : ${BASE_URL}/admin"
echo "  API Health Ready   : ${BASE_URL}/health/ready"
if [[ "$HAS_TLS" != "true" && -n "$DOMAIN" && "$DOMAIN" != "localhost" ]]; then
  echo
  echo "  Note: TLS is not enabled yet. Point DNS A record first, then run:"
  echo "    sudo certbot --nginx -d ${DOMAIN} && sudo systemctl reload nginx"
fi
echo
echo "Auto-Boot Services:"
echo "  nginx (frontend), postgresql, redis-server, atm-api, atm-worker"
if [[ "$SMTP_MODE" == "self" ]]; then
  echo "  postfix, opendkim (loopback SMTP relay -> 127.0.0.1:25)"
fi
echo "  Env file: $ETC_DIR/env"
echo

if [[ -n "$DOMAIN" && "$DOMAIN" != "localhost" ]]; then
  echo "DNS Records Required:"
  echo "  1) A Record (Web & API):"
  echo "     Type: A   | Host: ${DOMAIN}   | Value: ${SERVER_IP:-<YOUR_VPS_IP>}"
  echo
  echo "DNS Records for Email Deliverability (${SMTP_FROM:-no-reply@${DOMAIN}}):"
  if [[ "$SMTP_MODE" == "self" ]]; then
    echo "  2) SPF (TXT):"
    echo "     Host: ${DOMAIN} (or @)"
    echo "     Value: v=spf1 a mx ip4:${SERVER_IP:-<YOUR_VPS_IP>} ~all"
    echo
    echo "  3) DKIM (TXT):"
    echo "     Host: atm._domainkey.${DOMAIN}"
    if [[ -n "$DKIM_DNS_RECORD" ]]; then
      echo "     Value: ${DKIM_DNS_RECORD}"
    else
      echo "     Value: (see /etc/opendkim/keys/${DOMAIN}/atm.txt)"
    fi
    echo
    echo "  4) DMARC (TXT):"
    echo "     Host: _dmarc.${DOMAIN}"
    echo "     Value: v=DMARC1; p=quarantine; rua=mailto:${ADMIN_EMAIL:-postmaster@${DOMAIN}}"
    echo
    echo "  5) Reverse DNS (PTR) & Outbound Port 25:"
    echo "     - Set PTR record for ${SERVER_IP:-<YOUR_VPS_IP>} -> ${DOMAIN} in your VPS provider panel."
    echo "     - Ensure your VPS provider permits outbound TCP port 25."
  else
    echo "  Configure the SPF, DKIM, and DMARC records provided by your external SMTP relay (${SMTP_HOST:-relay}) for ${DOMAIN}."
  fi
  echo
fi

if [[ "$SERVICES_STARTED" != "true" ]]; then
  echo "Pending manual values in $ETC_DIR/env (missing SMTP_HOST or TRON_API_KEY):"
  echo "  1. Set SMTP_* and TRON_API_KEY in $ETC_DIR/env"
  echo "  2. Start services: sudo systemctl start atm-api atm-worker"
  echo "  3. Bootstrap admin (if not done yet):"
  echo "     set -a && source $ETC_DIR/env && set +a"
  echo "     $APP_DIR/bin/atm-admin bootstrap --email admin@yourdomain.com --password '...' --name Admin"
fi
echo "Next inside the UI: sign in at ${BASE_URL}/login, enable TOTP 2FA, verify/import watch-only TRON addresses in Admin -> Wallets, and enable subscription plans."
echo "================================================================="
