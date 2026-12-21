#!/usr/bin/env bash
set -euo pipefail

# Downloads official Google crawler IP ranges (common-crawlers.json & special-crawlers.json)
# and Meta/Facebook AS32934 announced IP ranges, collapses overlapping prefixes per provider,
# and writes backend/internal/crawlers/data/crawlers.csv for verified crawler IP ownership.

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT_FILE="${1:-$ROOT_DIR/backend/internal/crawlers/data/crawlers.csv}"
mkdir -p "$(dirname "$OUT_FILE")"

python3 - "$OUT_FILE" <<'PY'
import csv
import ipaddress
import json
import os
import sys
import urllib.request

out_path = sys.argv[1]

google_urls = [
    "https://developers.google.com/static/crawling/ipranges/common-crawlers.json",
    "https://developers.google.com/static/crawling/ipranges/special-crawlers.json",
]

meta_urls = [
    "https://stat.ripe.net/data/announced-prefixes/data.json?resource=AS32934",
]

by_provider = {"google": [[], []], "facebook": [[], []]}  # [v4_list, v6_list]

def add_prefix(provider: str, raw_cidr: str):
    net = ipaddress.ip_network(raw_cidr.strip(), strict=False)
    idx = 0 if net.version == 4 else 1
    by_provider[provider][idx].append(net)

for url in google_urls:
    req = urllib.request.Request(url, headers={"User-Agent": "adflux-crawler-updater/1.0"})
    with urllib.request.urlopen(req, timeout=20) as resp:
        data = json.load(resp)
    for item in data.get("prefixes", []):
        cidr = item.get("ipv4Prefix") or item.get("ipv6Prefix")
        if cidr:
            add_prefix("google", cidr)

for url in meta_urls:
    req = urllib.request.Request(url, headers={"User-Agent": "adflux-crawler-updater/1.0"})
    with urllib.request.urlopen(req, timeout=20) as resp:
        data = json.load(resp)
    for item in data.get("data", {}).get("prefixes", []):
        cidr = item.get("prefix")
        if cidr:
            add_prefix("facebook", cidr)

# Ensure baseline canonical Meta crawler ranges are always included even if announced differently.
for fallback in [
    "31.13.24.0/21",
    "31.13.64.0/18",
    "66.220.144.0/20",
    "69.63.176.0/20",
    "69.171.224.0/19",
    "129.134.0.0/16",
    "157.240.0.0/16",
    "173.252.64.0/18",
    "185.60.216.0/22",
    "2a03:2880::/32",
]:
    add_prefix("facebook", fallback)

rows = []
for provider in ("google", "facebook"):
    for v_idx in (0, 1):
        for net in ipaddress.collapse_addresses(by_provider[provider][v_idx]):
            rows.append((provider, str(net)))

tmp_path = out_path + ".tmp"
with open(tmp_path, "w", encoding="ascii", newline="") as f:
    w = csv.writer(f)
    for provider, cidr in rows:
        w.writerow([provider, cidr])
os.replace(tmp_path, out_path)
print(f"Generated {len(rows)} collapsed crawler CIDR ranges -> {out_path} ({os.path.getsize(out_path)} bytes)")
PY
