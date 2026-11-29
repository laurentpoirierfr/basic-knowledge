#!/usr/bin/env bash
# Démonstration du chapitre III.4 : découper un système.
#   ./demo.sh
# Nécessite docker (ou podman) et Go. Le conteneur est supprimé à la fin.
# Les durées de la section 1 dépendent de la machine ; les sections 2 et 3
# donnent la même sortie à chaque exécution.
set -euo pipefail
cd "$(dirname "$0")"

IMAGE=docker.io/library/postgres:18
NOM=demo-decouper
docker rm -f "$NOM" >/dev/null 2>&1 || true
trap 'docker rm -f "$NOM" >/dev/null 2>&1 || true' EXIT
docker run -d --name "$NOM" -p 55444:5432 -e POSTGRES_PASSWORD=demo "$IMAGE" >/dev/null
until docker exec "$NOM" pg_isready -U postgres -q 2>/dev/null; do sleep 1; done
sleep 2

ADMIN_URL="postgres://postgres:demo@localhost:55444/postgres" \
COMMANDE_URL="postgres://module_commande:demo@localhost:55444/postgres" \
	go run .
