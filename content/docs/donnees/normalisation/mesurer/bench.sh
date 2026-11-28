#!/usr/bin/env bash
# Rejoue le banc d'essai du chapitre I.5 (normalisation) sur PostgreSQL 18.
#   ./bench.sh
# Nécessite docker (ou podman). Le conteneur est supprimé à la fin.
set -euo pipefail
cd "$(dirname "$0")"

NOM=bench-normalisation
IMAGE=docker.io/library/postgres:18

docker rm -f "$NOM" >/dev/null 2>&1 || true
docker run -d --name "$NOM" -e POSTGRES_PASSWORD=demo "$IMAGE" >/dev/null
trap 'docker rm -f "$NOM" >/dev/null 2>&1' EXIT
until docker exec "$NOM" pg_isready -U postgres -q 2>/dev/null; do sleep 1; done
sleep 1

docker exec -i "$NOM" psql -U postgres -q -X < bench.sql
