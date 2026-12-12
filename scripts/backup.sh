#!/usr/bin/env bash
set -euo pipefail
umask 077
out="${1:-backups/voltmesh-$(date -u +%Y%m%dT%H%M%SZ).dump}"
mkdir -p "$(dirname "$out")"
if [[ -e "$out" ]]; then echo "Refusing to overwrite $out" >&2; exit 1; fi
tmp=$(mktemp "${out}.XXXXXX")
trap 'rm -f "$tmp"' EXIT
docker compose exec -T db pg_dump -U cg -d chargegrid -Fc > "$tmp"
test -s "$tmp"
docker compose exec -T db pg_restore --list < "$tmp" >/dev/null
mv -n "$tmp" "$out"
printf 'Backup saved: %s\n' "$out"
