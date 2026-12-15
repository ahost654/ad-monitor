# USDT Payment & Wallet Architecture

## Overview

Subscriptions settle in USDT on the TRON TRC20 network using exact integer micro-units (`1 USDT = 1,000,000` micro-units). Floating-point arithmetic is never used.

## Official Contract & Network Validation

- Configured official USDT TRC20 contract defaults to `TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t`.
- Customers cannot supply arbitrary contract addresses.
- `payments.Evaluate` rejects transactions that are:
  - Removed by a chain reorganization (`removed=true`)
  - Unsuccessful (`success=false`)
  - Wrong network, wrong token contract, or wrong recipient address
  - Non-positive amounts

## Invoice Lifecycle & Edge Cases

- **Immutable Plan Snapshot**: Checkout snapshots plan name, duration, campaign limit, and `price_micro` into `payment_invoices.plan_snapshot`. Later plan edits or disables do not alter open invoices.
- **Unique Deposit Address**: Each invoice receives a unique deposit address.
- **Partial & Multiple Payments**: `payment_allocations` sums confirmed transfers per invoice (`received_micro`). Partial payments leave the invoice in `underpaid` until the full amount is confirmed.
- **Overpayment**: Payments exceeding `amount_micro` mark the invoice `overpaid` and activate the subscription.
- **Late / Expired Payments**: Transfers occurring after `expires_at` or partial payments remaining after expiry transition the invoice to `manual_review` instead of automatically activating.
- **Idempotency & Checkpoints**: `blockchain_transactions` enforces `UNIQUE (network, tx_id, event_index)`. The worker persists `blockchain_scan_checkpoints` with an overlapping scan window (`-20` rows on mock; latest scanned block height on TRON) for restart recovery.

## Watch-Only Wallet & TronGrid Security

- **Address Validation**: Watch-only TRON addresses imported via `/admin/wallets`, `USDT_CONTRACT`, and `TREASURY_ADDRESS` are validated using Base58Check decoding (version byte `0x41` + double-SHA256 checksum).
- **Per-Address TRC20 Monitoring**: In production (`PAYMENT_PROVIDER=tron`), `ScanTron` polls TronGrid `/v1/accounts/{address}/transactions/trc20` per open invoice deposit address (with pagination), enforces `type=Transfer`, `decimals=6`, and exact `USDT_CONTRACT`, and checks `/wallet/gettransactioninfobyid` (`receipt.result=SUCCESS`) plus `/wallet/getnowblock` for exact confirmation tracking (`1..19+`).
- **Watch-Only Wallet Security**: The API and worker never store or accept private keys or recovery phrases. Automatic treasury sweeps remain disabled (`sweep_enabled: false`).
- **Production Pool**: In production (`WALLET_PROVIDER=watch`), administrators must import public watch-only `T...` deposit addresses via `/admin/wallets` (`POST /api/v1/admin/wallets/addresses`) before customers can create checkout invoices.

## Development vs Production

- **Local Development**: Uses `PAYMENT_PROVIDER=mock` and `WALLET_PROVIDER=mock`. Administrators can trigger deterministic outcomes (`exact`, `confirming`, `underpaid`, `overpaid`, `late`, `failed`, `fake_token`) from `/admin/payments`.
- **Production**: Startup validation rejects `mock` providers. Requires `TRON_API_KEY`, `TRON_API_URL`, pre-imported watch-only addresses, and `PAYMENT_CONFIRMATION_POLICY` (default `19`).
