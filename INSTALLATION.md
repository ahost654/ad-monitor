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
- **Outbound Email Ports**:
  - `25/tcp` outbound (required **only** if choosing self-hosted Postfix SMTP; many cloud providers block port 25 by default — open a support ticket to unblock or choose an external SMTP relay on port `587` / `465`)
- **Private Ports (localhost only)**: `5432` (PostgreSQL), `6379` (Redis), `8080` (Go API), `25` (loopback Postfix if self-hosted), `8891` (loopback OpenDKIM if self-hosted)
- **Domain & Credentials**:
  - A registered domain with DNS `A` / `AAAA` records pointing to your VPS IP
  - Either self-hosted Postfix (`no-reply@<domain>`) or external SMTP credentials (host, port, username, password, from address)
  - TronGrid API key (`TRON_API_KEY`) for TRON TRC20 USDT monitoring
  - Watch-only TRON (`T...`) deposit addresses from a wallet you control (can be entered during install)

---

## 2. One-Command Fresh Ubuntu Installation

SSH into your fresh **Ubuntu 24.04 LTS** server as `root` (or a `sudo` user) and clone or copy the repository (or extracted release bundle from `scripts/build-release.sh`):

```bash
git clone <your-repo-url> /tmp/ad-traffic-monitor
cd /tmp/ad-traffic-monitor
chmod +x installer/*.sh scripts/*.sh
```

Run the automated installer. When flags are omitted on an interactive terminal, it prompts for **all production settings** upfront so you never need to edit `/etc/ad-traffic-monitor/env` manually afterwards:

```bash
sudo ./installer/install.sh
```

Or run non-interactively with explicit flags (self-hosted Postfix + OpenDKIM example):

```bash
sudo ./installer/install.sh \
  --non-interactive \
  --domain monitor.yourdomain.com \
  --admin-email admin@yourdomain.com \
  --admin-password 'Use-A-Strong-Unique-Password-123' \
  --smtp-mode self \
  --tron-api-key 'your-trongrid-api-key' \
  --treasury-address 'TYourWatchOnlyTreasuryAddress...' \
  --wallet-addresses 'TDepositAddr1...,TDepositAddr2...' \
  --enable-tls \
  --configure-firewall
```

To use an external SMTP relay instead of `--smtp-mode self`, pass `--smtp-mode external --smtp-host smtp.yourprovider.com --smtp-port 587 --smtp-user ... --smtp-pass ... --smtp-from no-reply@yourdomain.com`.

### What `installer/install.sh` Automates

1. Prompts interactively for any omitted setting: domain, Let's Encrypt TLS, initial admin email/name/password, SMTP mode (self-hosted Postfix `no-reply@<domain>` vs external relay), TronGrid API key, optional treasury address, optional initial watch-only TRON deposit addresses, and UFW firewall.
2. Installs `postgresql`, `redis-server`, `nginx`, `certbot`, `python3-certbot-nginx`, `ufw`, `curl`, `openssl` — plus `postfix`, `opendkim`, and `opendkim-tools` when `--smtp-mode self` is selected.
3. Installs **Go 1.27.5** and **Node.js 24 LTS** automatically if prebuilt binaries are absent and builds `atm-api`, `atm-worker`, `atm-admin`, and `frontend/dist`.
4. Creates the restricted `atm` system user, `/opt/ad-traffic-monitor`, `/etc/ad-traffic-monitor`, and `/var/backups/ad-traffic-monitor`.
5. Initializes PostgreSQL (`atm` role with a randomly generated password and `atm` database) and binds Redis to `127.0.0.1`.
6. Generates `/etc/ad-traffic-monitor/env` with random `DB_PASS`, `SESSION_SECRET`, and `ENCRYPTION_KEY`, plus `DATABASE_URL`, `REDIS_URL`, `SMTP_*`, `TRON_API_KEY`, `APP_ENV=production`, `PAYMENT_PROVIDER=tron`, and `WALLET_PROVIDER=watch`.
7. If `--smtp-mode self` is selected, configures Postfix as a loopback-only send-only MTA (`inet_interfaces = loopback-only`, `SMTP_HOST=127.0.0.1`, `SMTP_PORT=25`, `SMTP_FROM=no-reply@<domain>`) and generates a 2048-bit OpenDKIM key (`atm._domainkey.<domain>`).
8. Applies Goose database migrations (`atm-admin migrate`), bootstraps the administrator (`atm-admin bootstrap`), and imports any supplied watch-only TRON addresses (`atm-admin import-wallets`).
9. Installs and enables all boot services via `systemd`:
   - `postgresql.service` and `redis-server.service` (data & cache)
   - `atm-api.service` and `atm-worker.service` (Go backend API & worker)
   - `nginx.service` (serves the built frontend from `/opt/ad-traffic-monitor/frontend/dist`, proxies `/api/` and `/health/`, and terminates HTTPS)
   - `postfix.service` and `opendkim.service` (when self-hosted SMTP is chosen)
   - `certbot.timer` (auto-renews TLS certificates when `--enable-tls` is used)
10. Schedules daily PostgreSQL backups at `02:15 UTC` (`/etc/cron.d/ad-traffic-monitor-backup`), configures UFW (`--configure-firewall`), starts services, and prints your final URLs (`/`, `/app`, `/login`, `/admin`, `/health/ready`) and exact DNS records (including SPF, DKIM TXT, DMARC, and PTR/rDNS).

---

## 3. Email DNS Records (Self-Hosted Postfix)

When choosing self-hosted Postfix (`--smtp-mode self`), `install.sh` prints your exact generated DKIM record at the end of execution. Add these records in your DNS provider and VPS panel:

| Record Type | Host / Name | Value | Purpose |
|---|---|---|---|
| `A` | `monitor.yourdomain.com` | `<YOUR_VPS_IP>` | Routes web/API traffic & satisfies `a` in SPF |
| `TXT` (SPF) | `monitor.yourdomain.com` (or `@`) | `v=spf1 a mx ip4:<YOUR_VPS_IP> ~all` | Authorizes your VPS IP to send `no-reply@domain` |
| `TXT` (DKIM) | `atm._domainkey.monitor.yourdomain.com` | Printed by `install.sh` from `/etc/opendkim/keys/<domain>/atm.txt` | Cryptographically signs outgoing emails |
| `TXT` (DMARC) | `_dmarc.monitor.yourdomain.com` | `v=DMARC1; p=quarantine; rua=mailto:admin@yourdomain.com` | Tells inbox providers how to handle SPF/DKIM failures |
| `PTR` (rDNS) | `<YOUR_VPS_IP>` (in VPS panel) | `monitor.yourdomain.com` | Prevents Gmail/Outlook spam rejections on direct port 25 delivery |

> **VPS Port 25 Notice**: Self-hosted Postfix delivers directly over outbound TCP port `25`. Many cloud hosts (AWS, GCP, Azure, Hetzner, DigitalOcean, Vultr) restrict outbound TCP/25 on new accounts until verified. If outbound `25` is blocked, switch `/etc/ad-traffic-monitor/env` to an external SMTP relay on port `587` (`SMTP_HOST`, `SMTP_PORT=587`, `SMTP_USERNAME`, `SMTP_PASSWORD`) and run `sudo systemctl restart atm-api atm-worker`.

---

## 4. Post-Install Production Checklist (Mandatory Before Taking Real USDT Payments)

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

## 5. Day-2 Operations (Upgrades, Backups, Logs, Uninstall)

- **Links**:
  - Landing Page: `https://monitor.yourdomain.com/`
  - Customer Dashboard: `https://monitor.yourdomain.com/app`
  - Sign-In / Admin Login: `https://monitor.yourdomain.com/login`
  - Admin Console: `https://monitor.yourdomain.com/admin`
- **Health Check**: `curl -fsS https://monitor.yourdomain.com/health/ready` -> `{"status":"ready"}`
- **Import Additional Watch-Only TRON Addresses via CLI**:
  ```bash
  set -a && source /etc/ad-traffic-monitor/env && set +a
  sudo -E /opt/ad-traffic-monitor/bin/atm-admin import-wallets --addresses "TAddr1...,TAddr2..."
  ```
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
