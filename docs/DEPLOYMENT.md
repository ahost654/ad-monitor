# Linux Deployment Guide (Ubuntu 24.04 LTS)

> For a complete fresh-server walkthrough, required/recommended version matrix, and one-command installation flags, see [INSTALLATION.md](../INSTALLATION.md).

## Prerequisites

- Ubuntu 24.04 LTS (`linux/amd64`)
- Domain DNS A/AAAA records pointing to the server
- Root / `sudo` access
- Production credentials: SMTP relay, TronGrid API key (`TRON_API_KEY`), watch-only TRON deposit addresses, treasury address

## 1. Build Release Bundle (or build on server)

From a development machine or CI runner with Go 1.27+ and Node 24+:

```bash
./scripts/build-release.sh dist-release
```

## 2. Install on Ubuntu 24.04 LTS

Copy the repository or `dist-release/` to the server and run:

```bash
sudo ./installer/install.sh
```

This installs PostgreSQL, Redis, Nginx, Certbot, creates the `atm` system user, installs binaries under `/opt/ad-traffic-monitor/bin/`, copies frontend assets to `/opt/ad-traffic-monitor/frontend/dist/`, installs systemd units (`atm-api.service`, `atm-worker.service`), and prepares `/etc/ad-traffic-monitor/env`.

## 3. Configure Database & Production Secrets

Create the PostgreSQL role and database (listening on `127.0.0.1` only):

```bash
sudo -u postgres psql -c "CREATE USER atm WITH PASSWORD 'REPLACE_WITH_STRONG_PASSWORD';"
sudo -u postgres psql -c "CREATE DATABASE atm OWNER atm;"
```

Edit `/etc/ad-traffic-monitor/env` with production values:
- `APP_ENV=production`
- `APP_URL=https://your-domain.com`
- `CORS_ORIGINS=https://your-domain.com`
- `TRUSTED_PROXY=true`
- `SESSION_SECRET`: 32+ random characters (`openssl rand -hex 32`)
- `ENCRYPTION_KEY`: base64 for 32 random bytes (`openssl rand -base64 32`)
- `PAYMENT_PROVIDER=tron`
- `WALLET_PROVIDER=watch`
- `TRON_API_KEY=<your-trongrid-key>`
- `TREASURY_ADDRESS=<your-watch-only-treasury>`
- Real `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM`

## 4. Migrate & Bootstrap Administrator

```bash
set -a && source /etc/ad-traffic-monitor/env && set +a
/opt/ad-traffic-monitor/bin/atm-admin migrate
/opt/ad-traffic-monitor/bin/atm-admin bootstrap \
  --email admin@your-domain.com \
  --password 'Use-A-Strong-Unique-Password-123' \
  --name 'Platform Admin'
```

Sign in and enable TOTP two-factor authentication immediately in **Settings**. Production `/api/v1/admin/*` routes require `totp_enabled = true`. Then import watch-only TRON addresses in **Admin -> Wallets** and enable desired plans in **Admin -> Subscription Plans**.

## 5. Nginx & TLS

Update `server_name` and certificate paths in `/etc/nginx/sites-available/ad-traffic-monitor.conf`, issue TLS certificates via Certbot, and start services:

```bash
sudo certbot --nginx -d your-domain.com
sudo nginx -t && sudo systemctl reload nginx
sudo systemctl enable --now atm-api atm-worker
```

## 6. Upgrades, Backups & Restore

- **Upgrade**: `sudo ./installer/upgrade.sh` (creates automatic backup, stops services, swaps binaries/assets, migrates, restarts, verifies `/health/ready`).
- **Backup**: `sudo ./scripts/backup.sh` (writes compressed `pg_dump` custom archive to `/var/backups/ad-traffic-monitor` with `0600` permissions).
- **Restore**: `sudo ./scripts/restore.sh /var/backups/ad-traffic-monitor/atm-YYYYMMDDTHHMMSSZ.dump`.

## 7. Uninstallation

```bash
sudo systemctl disable --now atm-api atm-worker
sudo rm -f /etc/systemd/system/atm-api.service /etc/systemd/system/atm-worker.service
sudo systemctl daemon-reload
sudo rm -f /etc/nginx/sites-enabled/ad-traffic-monitor.conf /etc/nginx/sites-available/ad-traffic-monitor.conf
sudo systemctl reload nginx
sudo rm -rf /opt/ad-traffic-monitor /etc/ad-traffic-monitor
```
