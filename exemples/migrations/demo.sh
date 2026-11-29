#!/usr/bin/env bash
# Démonstration du chapitre I.9 : migrations de schéma sans interruption, avec
# golang-migrate et PostgreSQL 18.
#   ./demo.sh
# Nécessite docker (ou podman) et Go. Le conteneur est supprimé à la fin.
# Les durées varient d'une exécution à l'autre ; tout le reste est identique.
set -euo pipefail
cd "$(dirname "$0")"

IMAGE=docker.io/library/postgres:18
NOM=demo-migrations
docker rm -f "$NOM" >/dev/null 2>&1 || true
trap 'docker rm -f "$NOM" >/dev/null 2>&1 || true' EXIT
docker run -d --name "$NOM" -p 55447:5432 -e POSTGRES_PASSWORD=demo "$IMAGE" >/dev/null
until docker exec "$NOM" pg_isready -U postgres -q 2>/dev/null; do sleep 1; done
sleep 2

BASE_URL="postgres://postgres:demo@localhost:55447/postgres?sslmode=disable" go run .
