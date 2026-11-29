#!/usr/bin/env bash
# Démonstration du chapitre III.3 : architecture hexagonale.
#   1. les tests du domaine, sans base ni HTTP, avec le test d'architecture ;
#   2. les dépendances de chaque paquet ;
#   3 et 4. le même scénario HTTP sur l'adaptateur en mémoire et sur PostgreSQL 18.
#   ./demo.sh
# Nécessite docker (ou podman) et Go. Le conteneur est supprimé à la fin.
set -euo pipefail
cd "$(dirname "$0")"

MODULE=$(go list -f '{{.Module.Path}}' .)

echo "=== 1. Les tests du domaine : ni base de données, ni HTTP"
go test -count=1 -v ./internal/commande 2>&1 | grep -E '^(--- |ok|FAIL)' \
	| sed -E 's/ \([0-9.]+s\)$//; s/\t[0-9.]+s$//'

echo
echo "=== 2. Ce que chaque paquet importe, hors bibliothèque standard"
for p in internal/commande internal/adaptateur/memoire internal/adaptateur/web internal/adaptateur/postgres; do
	deps=$(go list -deps -f '{{if not .Standard}}{{with .Module}}{{.Path}}{{end}}|{{.ImportPath}}{{end}}' "./$p" \
		| awk -F'|' -v m="$MODULE" -v soi="$MODULE/$p" '
			$2 == soi { next }
			$1 == m { sub(m "/", "", $2); print $2; next }
			{ print $1 }' | sort -u | paste -sd ' ')
	printf '%-28s → %s\n' "$p" "${deps:-rien}"
done

IMAGE=docker.io/library/postgres:18
NOM=demo-hexagonale
docker rm -f "$NOM" >/dev/null 2>&1 || true
trap 'docker rm -f "$NOM" >/dev/null 2>&1 || true' EXIT
docker run -d --name "$NOM" -p 55443:5432 -e POSTGRES_PASSWORD=demo "$IMAGE" >/dev/null
until docker exec "$NOM" pg_isready -U postgres -q 2>/dev/null; do sleep 1; done
sleep 2

echo
BASE_URL="postgres://postgres:demo@localhost:55443/postgres" go run .
