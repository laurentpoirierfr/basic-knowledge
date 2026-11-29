#!/usr/bin/env bash
# Démonstration du chapitre III.2 : transaction distribuée et saga.
# Un conteneur PostgreSQL 18 (avec les transactions préparées activées) héberge
# un schéma par « service » : commande, stock, paiement, livraison, et l'état
# des sagas. Le programme Go joue l'orchestrateur.
#   ./demo.sh
# Nécessite docker (ou podman) et Go. Le conteneur est supprimé à la fin.
set -euo pipefail
cd "$(dirname "$0")"

IMAGE=docker.io/library/postgres:18
NOM=demo-saga

docker rm -f "$NOM" >/dev/null 2>&1 || true
trap 'docker rm -f "$NOM" >/dev/null 2>&1 || true' EXIT
docker run -d --name "$NOM" -p 55442:5432 -e POSTGRES_PASSWORD=demo "$IMAGE" \
	-c max_prepared_transactions=10 >/dev/null
until docker exec "$NOM" pg_isready -U postgres -q 2>/dev/null; do sleep 1; done
sleep 2

BASE_URL="postgres://postgres:demo@localhost:55442/postgres" go run .
