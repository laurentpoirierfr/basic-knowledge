#!/usr/bin/env bash
# Démonstration du chapitre III.5 : mettre en cache.
#   ./demo.sh
# Nécessite docker (ou podman) et Go. Le conteneur est supprimé à la fin.
# Les durées de la section 1 dépendent de la machine ; tout le reste donne la
# même sortie à chaque exécution.
set -euo pipefail
cd "$(dirname "$0")"

IMAGE=docker.io/library/postgres:18
NOM=demo-cache
docker rm -f "$NOM" >/dev/null 2>&1 || true
trap 'docker rm -f "$NOM" >/dev/null 2>&1 || true' EXIT
docker run -d --name "$NOM" -p 55445:5432 -e POSTGRES_PASSWORD=demo "$IMAGE" >/dev/null
until docker exec "$NOM" pg_isready -U postgres -q 2>/dev/null; do sleep 1; done
sleep 2

BASE_URL="postgres://postgres:demo@localhost:55445/postgres" go run .
