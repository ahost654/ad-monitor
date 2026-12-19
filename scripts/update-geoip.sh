#!/usr/bin/env bash
set -euo pipefail

# Downloads official public RIR delegated IPv4/IPv6 country allocation files,
# merges contiguous prefixes per ISO-3166-1 country code, and writes a compact
# gzipped CIDR->CC lookup database for Adflux internal/geoip.

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT_FILE="${1:-$ROOT_DIR/backend/internal/geoip/data/geoip.csv.gz}"
mkdir -p "$(dirname "$OUT_FILE")"

python3 - "$OUT_FILE" <<'PY'
import csv
import gzip
import ipaddress
import os
import sys
import urllib.request

out_path = sys.argv[1]
urls = [
    "https://ftp.arin.net/pub/stats/arin/delegated-arin-extended-latest",
    "https://ftp.ripe.net/pub/stats/ripencc/delegated-ripencc-latest",
    "https://ftp.apnic.net/pub/stats/apnic/delegated-apnic-latest",
    "https://ftp.lacnic.net/pub/stats/lacnic/delegated-lacnic-latest",
    "https://ftp.afrinic.net/pub/stats/afrinic/delegated-afrinic-latest",
]

v4_by_cc = {}
v6_by_cc = {}

for url in urls:
    print(f"Fetching {url} ...", flush=True)
    req = urllib.request.Request(url, headers={"User-Agent": "adflux-geoip-updater/1.0"})
    with urllib.request.urlopen(req, timeout=45) as resp:
        for raw in resp:
            line = raw.decode("ascii", "ignore").strip()
            if not line or line.startswith("#"):
                continue
            parts = line.split("|")
            if len(parts) < 7:
                continue
            cc, kind, start, val, status = parts[1], parts[2], parts[3], parts[4], parts[6]
            if status not in ("allocated", "assigned") or len(cc) != 2 or not cc.isalpha():
                continue
            cc = cc.upper()
            if kind == "ipv4":
                count = int(val)
                start_ip = ipaddress.IPv4Address(start)
                end_ip = ipaddress.IPv4Address(int(start_ip) + count - 1)
                v4_by_cc.setdefault(cc, []).extend(ipaddress.summarize_address_range(start_ip, end_ip))
            elif kind == "ipv6":
                prefix = int(val)
                net = ipaddress.IPv6Network(f"{start}/{prefix}", strict=False)
                v6_by_cc.setdefault(cc, []).append(net)

rows = []
for cc, nets in sorted(v4_by_cc.items()):
    for net in ipaddress.collapse_addresses(nets):
        rows.append((int(net.network_address), net.prefixlen, cc, str(net)))
for cc, nets in sorted(v6_by_cc.items()):
    for net in ipaddress.collapse_addresses(nets):
        rows.append((int(net.network_address), net.prefixlen, cc, str(net)))

tmp_path = out_path + ".tmp"
with gzip.open(tmp_path, "wt", encoding="ascii", newline="") as gz:
    w = csv.writer(gz)
    for _, _, cc, cidr in rows:
        w.writerow([cidr, cc])
os.replace(tmp_path, out_path)
print(f"Generated {len(rows)} collapsed CIDR ranges -> {out_path} ({os.path.getsize(out_path)} bytes)")
PY
