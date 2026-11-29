#!/usr/bin/env bash
# Démonstration du chapitre III.6 : authentification et autorisation.
#   ./demo.sh
# Nécessite docker (ou podman) et Go. Le conteneur est supprimé à la fin.
# La clé de signature est tirée à chaque exécution, mais rien de ce qui est
# affiché n'en dépend : la sortie est la même à chaque fois.
set -euo pipefail
cd "$(dirname "$0")"

IMAGE=docker.io/library/postgres:18
NOM=demo-authentification
docker rm -f "$NOM" >/dev/null 2>&1 || true
trap 'docker rm -f "$NOM" >/dev/null 2>&1 || true' EXIT
docker run -d --name "$NOM" -p 55446:5432 -e POSTGRES_PASSWORD=demo "$IMAGE" >/dev/null
until docker exec "$NOM" pg_isready -U postgres -q 2>/dev/null; do sleep 1; done
sleep 2

ADMIN_URL="postgres://postgres:demo@localhost:55446/postgres" \
APP_URL="postgres://app:demo@localhost:55446/postgres" \
	go run .
