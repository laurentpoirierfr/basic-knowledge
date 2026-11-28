#!/usr/bin/env bash
# Banc d'essai des types de clé primaire sur PostgreSQL 18.
#   ./bench.sh            5 000 000 lignes par table
#   ./bench.sh 1000000    autre volume
# Nécessite docker (ou podman). Le conteneur est supprimé à la fin.
set -euo pipefail
cd "$(dirname "$0")"

LIGNES=${1:-5000000}
NOM=bench-cle
IMAGE=docker.io/library/postgres:18
psql() { docker exec -i "$NOM" psql -U postgres -q -X "$@"; }
attendre() { until docker exec "$NOM" pg_isready -U postgres -q 2>/dev/null; do sleep 1; done; sleep 1; }

docker rm -f "$NOM" >/dev/null 2>&1 || true
docker run -d --name "$NOM" -e POSTGRES_PASSWORD=bench "$IMAGE" >/dev/null
trap 'docker rm -f "$NOM" >/dev/null 2>&1' EXIT
attendre

psql -v lignes="$LIGNES" < bench.sql 2>&1 | grep -v NOTICE

echo
echo "Lectures à froid (cle, echantillon, pages lues, durée en ms)"
for t in k_bigint k_uuid_v4 k_uuid_v7 k_uuid_texte; do
  for e in point recentes; do
    docker restart "$NOM" >/dev/null && attendre
    { echo "CREATE FUNCTION pg_temp.plan(q text) RETURNS json LANGUAGE plpgsql AS \$\$
DECLARE r json; BEGIN EXECUTE 'EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) ' || q INTO r; RETURN r; END \$\$;"
      cat lecture.sql; } | psql -v t="$t" -v echantillon="$e"
  done
done
