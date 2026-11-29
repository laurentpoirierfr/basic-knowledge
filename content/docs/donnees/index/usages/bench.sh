#!/usr/bin/env bash
# Rejoue la démonstration du chapitre I.8 (index) sur PostgreSQL 18.
#   ./bench.sh
# Nécessite docker (ou podman). Le conteneur est supprimé à la fin.
set -euo pipefail
cd "$(dirname "$0")"

NOM=bench-index
IMAGE=docker.io/library/postgres:18   # nom complet : podman refuse les noms courts

docker rm -f "$NOM" >/dev/null 2>&1 || true
docker run -d --name "$NOM" -e POSTGRES_PASSWORD=demo "$IMAGE" >/dev/null
trap 'docker rm -f "$NOM" >/dev/null 2>&1' EXIT
until docker exec "$NOM" pg_isready -U postgres -q 2>/dev/null; do sleep 1; done
sleep 1

docker exec -i "$NOM" sh -c 'psql -U postgres -q -X 2>&1' < bench.sql   # erreurs à leur place

