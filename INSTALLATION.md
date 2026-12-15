# Installation Guide (Fresh Ubuntu Server)

This guide covers deploying **Ad Traffic Monitor** to a fresh Ubuntu Server installation, including required and recommended software versions, automated installation, manual installation, and production verification.

---

## 1. Operating System & Version Matrix

### Supported Operating Systems

| Component | Minimum Required | Recommended | Notes |
|---|---|---|---|
| **Operating System** | Ubuntu 22.04 LTS (`linux/amd64`) | **Ubuntu 24.04 LTS** (`linux/amd64`) | Systemd + apt packages required |
| **Architecture** | `x86_64` / `amd64` | `x86_64` / `amd64` | Static Go binaries built for `linux/amd64` |
| **PostgreSQL** | `16` | **`16` (`16.x`)** | Default on Ubuntu 24.04 LTS |
| **Redis** | `7.0` | **`7.x`** | Default on Ubuntu 24.04 LTS |
| **Nginx** | `1.22` | **`1.24+`** | TLS termination, static frontend, API proxy |
| **Certbot** | `2.0` | **`2.9+`** | Let's Encrypt HTTPS certificates |
| **OpenSSL** | `3.0` | **`3.0+`** | Secret generation (`rand -hex`, `rand -base64`) |
| **Go** *(if building from source)* | `1.27` | **`1.27.5`** | Installed automatically by `installer/install.sh` if missing |
| **Node.js** *(if building from source)* | `24.0` | **`24.24.0` LTS** | Installed automatically by `installer/install.sh` if missing |

### Server Sizing & Network Requirements

- **Minimum**: 2 vCPU, 2 GB RAM, 20 GB SSD
- **Recommended**: 2–4 vCPU, 4 GB RAM, 40 GB+ SSD
- **Public Ports**: `22/tcp` (SSH), `80/tcp` (HTTP / ACME), `443/tcp` (HTTPS)
- **Private Ports (localhost only)**: `5432` (PostgreSQL), `6379` (Redis), `8080` (Go API)
- **Domain & Credentials**:
  - A registered domain with DNS `A` / `AAAA` records pointing to your VPS IP
  - Production SMTP credentials (host, port, username, password, from address)
  - TronGrid API key (`TRON_API_KEY`) for TRON TRC20 USDT monitoring
  - A pool of public **watch-only** TRON (`T...`) deposit addresses from a wallet you control

---

## 2. One-Command Fresh Ubuntu Installation

SSH into your fresh **Ubuntu 24.04 LTS** server as `root` (or a `sudo` user) and clone or copy the repository (or extracted release bundle from `scripts/build-release.sh`):

```bash
git clone <your-repo-url> /tmp/ad-traffic-monitor
cd /tmp/ad-traffic-monitor
chmod +x installer/*.sh scripts/*.sh
```

Run the automated installer with your domain and production credentials:

```bash
sudo ./installer/install.sh \
  --domain monitor.yourdomain.com \
  --admin-email admin@yourdomain.com \
  --admin-password 'Use-A-Strong-Unique-Password-123' \
  --smtp-host smtp.yourprovider.com \
  --smtp-port 587 \
  --smtp-user your-smtp-user \
  --smtp-pass 'your-smtp-password' \
  --smtp-from noreply@yourdomain.com \
  --tron-api-key 'your-trongrid-api-key' \
  --treasury-address 'TYourWatchOnlyTreasuryAddress...' \
  --enable-tls \
  --configure-firewall
```

### What `installer/install.sh` Automates

1. Installs `postgresql`, `redis-server`, `nginx`, `certbot`, `python3-certbot-nginx`, `ufw`, `curl`, `openssl`.
2. Installs **Go 1.27.5** and **Node.js 24 LTS** automatically if prebuilt binaries are absent and builds `atm-api`, `atm-worker`, `atm-admin`, and `frontend/dist`.
3. Creates the restricted `atm` system user, `/opt/ad-traffic-monitor`, `/etc/ad-traffic-monitor`, and `/var/backups/ad-traffic-monitor`.
4. Initializes PostgreSQL (`atm` role with a randomly generated password and `atm` database) and binds Redis to `127.0.0.1`.
5. Generates `/etc/ad-traffic-monitor/env` with fresh cryptographic `SESSION_SECRET` and `ENCRYPTION_KEY`, `APP_ENV=production`, `PAYMENT_PROVIDER=tron`, and `WALLET_PROVIDER=watch`.
6. Applies Goose database migrations (`atm-admin migrate`) and bootstraps the initial administrator.
7. Installs and enables all boot services via `systemd`:
   - `postgresql.service` and `redis-server.service` (data & cache)
   - `atm-api.service` and `atm-worker.service` (Go backend API & worker)
   - `nginx.service` (serves the built frontend from `/opt/ad-traffic-monitor/frontend/dist`, proxies `/api/` and `/health/`, and terminates HTTPS)
   - `certbot.timer` (auto-renews TLS certificates when `--enable-tls` is used)
8. Schedules daily PostgreSQL backups at `02:15 UTC` (`/etc/cron.d/ad-traffic-monitor-backup`), configures UFW (`--configure-firewall`), and starts services.

> If you omit `--smtp-host` or `--tron-api-key`, the installer prepares everything cleanly without starting `atm-api`/`atm-worker` until you add those values to `/etc/ad-traffic-monitor/env`.

---

- **No manual server edits required after `install.sh`**: Next milestone adds full interactive prompts and optional self-hosted Postfix (`no-reply@<domain>`) directly to `installer/install.sh`.

## 3. Post-Install Production Checklist (Mandatory Before Taking Real USDT Payments)

1. **Sign in as Administrator** at `https://monitor.yourdomain.com/login` using your bootstrapped `--admin-email` and `--admin-password`.
2. **Enable TOTP Two-Factor Authentication** immediately in **Settings**:
   - In `APP_ENV=production`, all `/api/v1/admin/*` endpoints reject requests until `totp_enabled` is `true` on your admin account.
   - Save your 8 single-use recovery codes offline.
3. **Import Watch-Only TRON Deposit Addresses**:
   - Go to **Admin Console → Wallets**.
   - Paste a batch of public TRON (`T...`) addresses derived from a wallet/custody account you control (one per line).
   - **Never** paste private keys or seed phrases anywhere in the application or `.env`.
   - Each concurrent customer checkout reserves one `available` address; expired invoices with zero transactions are automatically recycled 24 hours after expiration.
4. **Enable Subscription Plans**:
   - Go to **Admin Console → Subscription Plans**.
   - Review USDT prices and toggle on the combinations you want to offer.
5. **Review Legal Policy Pages**:
   - Customize the template drafts under `frontend/src/features/public/LegalPage.tsx` (Terms of Service, Privacy Policy, Acceptable Use Policy, Refund Policy) with your legal counsel and rebuild (`npm run build`).
6. **Verify One Live TRC20 Transfer**:
   - Create a test customer account, verify email via your production SMTP, check out a low-priced plan, send a real small USDT TRC20 transfer, and confirm `Admin → Logs` shows healthy `payments.scan` execution and automatic subscription activation after 19 confirmations.

---

## 4. Day-2 Operations (Upgrades, Backups, Logs, Uninstall)

- **Health Check**: `curl -fsS https://monitor.yourdomain.com/health/ready` -> `{"status":"ready"}`
- **Service Logs**:
  ```bash
  sudo journalctl -u atm-api -u atm-worker -f
  ```
- **Upgrade**:
  ```bash
  cd /tmp/ad-traffic-monitor && git pull
  sudo ./installer/upgrade.sh
  ```
- **Manual Backup & Restore**:
  ```bash
  sudo /opt/ad-traffic-monitor/scripts/backup.sh
  sudo /opt/ad-traffic-monitor/scripts/restore.sh /var/backups/ad-traffic-monitor/atm-YYYYMMDDTHHMMSSZ.dump
  ```
- **Uninstall**: See [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md#7-uninstallation).
