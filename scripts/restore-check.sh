#!/usr/bin/env bash
# Restore a plain PostgreSQL logical backup to a new scratch database only.
set -euo pipefail
dump="${1:?usage: bash scripts/restore-check.sh BACKUP.dump}"
test -s "$dump"
scratch="voltmesh_restore_$(date +%s)_$$"
docker compose exec -T db createdb -U cg "$scratch"
trap 'docker compose exec -T db dropdb -U cg "$scratch"' EXIT
docker compose exec -T db pg_restore -U cg -d "$scratch" --exit-on-error --no-owner < "$dump"
docker compose exec -T db psql -U cg -d "$scratch" -v ON_ERROR_STOP=1 -c 'SELECT count(*) AS stations FROM stations; SELECT count(*) AS sessions FROM sessions;'
echo "Restore check completed; scratch database will be removed."
