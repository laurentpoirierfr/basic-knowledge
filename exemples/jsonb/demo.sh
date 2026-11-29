#!/usr/bin/env bash
# Lance PostgreSQL 18 dans un conteneur, puis la démonstration Go de l'annexe A (jsonb, sqlc).
#   ./demo.sh
# Nécessite docker (ou podman) et Go 1.24 ou plus. Le conteneur est supprimé à la fin.
set -euo pipefail
cd "$(dirname "$0")"

NOM=demo-jsonb
PORT=55435
IMAGE=docker.io/library/postgres:18

docker rm -f "$NOM" >/dev/null 2>&1 || true
docker run -d --name "$NOM" -e POSTGRES_PASSWORD=demo -p "$PORT:5432" "$IMAGE" >/dev/null
trap 'docker rm -f "$NOM" >/dev/null 2>&1' EXIT
until docker exec "$NOM" pg_isready -U postgres -q 2>/dev/null; do sleep 1; done
sleep 2

DATABASE_URL="postgres://postgres:demo@localhost:$PORT/postgres" go run .
