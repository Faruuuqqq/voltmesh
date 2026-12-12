#!/usr/bin/env bash
set -euo pipefail
# Isolated, loopback-only Compose project. Do not expose it publicly.
file=.env.private-demo
if [[ ! -e "$file" ]]; then
  umask 077
  {
    printf 'POSTGRES_PASSWORD=%s\n' "$(openssl rand -hex 24)"
    printf 'JWT_SECRET=%s\n' "$(openssl rand -hex 32)"
    printf 'DEVICE_SECRET=%s\n' "$(openssl rand -hex 32)"
    printf 'SIM_KEY=%s\n' "$(openssl rand -hex 32)"
    printf 'DISPATCH_RPC_SECRET=%s\n' "$(openssl rand -hex 32)"
    printf 'DEMO_PASSWORD=%s\n' "$(openssl rand -hex 16)"
    printf 'STATIONS=20\nHISTORY=false\nPORT=8080\n'
  } > "$file"
fi
docker compose --env-file "$file" -p voltmesh-private up --build -d
echo "Private demo at http://127.0.0.1:8080. Sign in as admin@chargegrid.local."
echo "Read DEMO_PASSWORD from $file privately; do not share this file."
