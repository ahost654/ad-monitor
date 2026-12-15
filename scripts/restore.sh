#!/usr/bin/env bash
set -euo pipefail

# Restore a PostgreSQL custom-format backup created by scripts/backup.sh.
# Usage: DATABASE_URL=postgres://... ./scripts/restore.sh /path/to/atm-TIMESTAMP.dump

DUMP_FILE="${1:-}"
if [[ -z "$DUMP_FILE" || ! -f "$DUMP_FILE" ]]; then
  echo "Usage: DATABASE_URL=... $0 /path/to/atm-TIMESTAMP.dump" >&2
  exit 1
fi

if [[ -z "${DATABASE_URL:-}" ]]; then
  if [[ -f /etc/ad-traffic-monitor/env ]]; then
    set -a
    # shellcheck disable=SC1091
    source /etc/ad-traffic-monitor/env
    set +a
  fi
fi

if [[ -z "${DATABASE_URL:-}" ]]; then
  echo "DATABASE_URL is required" >&2
  exit 1
fi

pg_restore --clean --if-exists --no-owner --no-privileges --dbname="$DATABASE_URL" "$DUMP_FILE"
echo "Database restored from $DUMP_FILE"
