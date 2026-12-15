#!/usr/bin/env bash
set -euo pipefail

# Create a compressed PostgreSQL custom-format backup.
# Usage: DATABASE_URL=postgres://... ./scripts/backup.sh [backup_dir]

BACKUP_DIR="${1:-/var/backups/ad-traffic-monitor}"
RETENTION_DAYS="${BACKUP_RETENTION_DAYS:-14}"
TIMESTAMP="$(date -u +%Y%m%dT%H%M%SZ)"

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

mkdir -p "$BACKUP_DIR"
chmod 700 "$BACKUP_DIR"

OUT_FILE="$BACKUP_DIR/atm-${TIMESTAMP}.dump"
pg_dump --format=custom --no-owner --no-privileges --file="$OUT_FILE" "$DATABASE_URL"
chmod 600 "$OUT_FILE"

find "$BACKUP_DIR" -name 'atm-*.dump' -type f -mtime +"$RETENTION_DAYS" -delete
echo "Backup created: $OUT_FILE"
