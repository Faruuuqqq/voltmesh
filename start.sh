#!/bin/sh
set -eu
cd "$(dirname "$0")"
docker compose up --build -d
echo "VoltMesh sedang dimulai. Port lokal:"
docker compose port api 8080
