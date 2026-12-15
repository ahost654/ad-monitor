# Ad Traffic Monitor

Self-hosted campaign management, transparent destination routing, traffic analytics, and USDT subscription billing.

Customers connect a website and a destination. The platform enforces subscription limits, records privacy-conscious traffic statistics, and verifies USDT payments. Routing stays transparent: every eligible visitor is sent to the configured destination, and the original website remains available when the campaign or the platform cannot serve the request.

## Stack

- React, TypeScript, Vite, Tailwind CSS, and shadcn/ui
- Go API and background worker
- PostgreSQL, Redis, and Nginx
- Ubuntu 24.04 LTS for production

## Local development

Requirements: Node.js 24, Go 1.27, and Docker Compose.

```bash
cp .env.example .env
docker compose up -d
cd backend && go test ./...
cd frontend && npm install && npm run dev
```

The API listens on `http://localhost:8080`. The Vite dev server listens on `http://localhost:5173` and proxies `/api` to the API.

Mailpit captures local email at `http://localhost:8025`.

Create the first administrator after migrations have run:

```bash
cd backend && go run ./cmd/admin bootstrap --email admin@example.com --password 'change-this-password' --name Admin
```

Payments use the deterministic mock provider in development. The API will not start in production with the mock provider. No real cryptocurrency transfer is required for local development.

## Documentation

- [Requirements](docs/REQUIREMENTS.md)
- [Architecture](docs/ARCHITECTURE.md)
- [Roadmap](docs/ROADMAP.md)
- [Progress](docs/PROGRESS.md)
- [Decisions](docs/DECISIONS.md)
- [Design system](DESIGN.md)

## Production

Production deployment needs a real SMTP service, a TronGrid API key (`TRON_API_KEY`), pre-imported watch-only TRON deposit addresses (`WALLET_PROVIDER=watch`), and unique values for `SESSION_SECRET` and `ENCRYPTION_KEY`. Do not commit those values. See [Installation Guide](INSTALLATION.md), [Deployment Guide](docs/DEPLOYMENT.md), and [Payment Architecture](docs/PAYMENTS.md).
