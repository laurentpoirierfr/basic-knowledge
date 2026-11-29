#!/usr/bin/env bash
# Démonstration du chapitre III.1 : une réplication PostgreSQL 18 en continu,
# un primaire et un réplica qui applique les changements avec 2 s de retard,
# puis le programme Go qui écrit sur l'un et lit sur l'autre.
#   ./demo.sh
# Nécessite docker (ou podman) et Go. Les conteneurs et le réseau sont supprimés à la fin.
set -euo pipefail
cd "$(dirname "$0")"

IMAGE=docker.io/library/postgres:18
RESEAU=demo-coherence
PRIMAIRE=demo-coherence-primaire
REPLICA=demo-coherence-replica
RETARD=2s   # recovery_min_apply_delay : le réplica attend 2 s avant d'appliquer

nettoyer() { docker rm -f "$PRIMAIRE" "$REPLICA" >/dev/null 2>&1 || true; docker network rm "$RESEAU" >/dev/null 2>&1 || true; }
nettoyer
trap nettoyer EXIT
docker network create "$RESEAU" >/dev/null

# Le primaire, qui accepte les connexions de réplication.
docker run -d --name "$PRIMAIRE" --network "$RESEAU" -p 55440:5432 \
	-e POSTGRES_PASSWORD=demo "$IMAGE" >/dev/null
until docker exec "$PRIMAIRE" pg_isready -U postgres -q 2>/dev/null; do sleep 1; done
sleep 2
docker exec "$PRIMAIRE" bash -c 'echo "host replication all all scram-sha-256" >> "$PGDATA/pg_hba.conf"'
docker exec "$PRIMAIRE" psql -U postgres -q -c 'SELECT pg_reload_conf()' >/dev/null

# Le réplica : une copie du primaire (pg_basebackup), qui suit son journal en continu.
docker run -d --name "$REPLICA" --network "$RESEAU" -p 55441:5432 \
	-e PGPASSWORD=demo --entrypoint bash "$IMAGE" -c "
		set -e
		mkdir -p \"\$PGDATA\" && chown postgres \"\$PGDATA\" && chmod 700 \"\$PGDATA\"
		gosu postgres pg_basebackup -h $PRIMAIRE -U postgres -D \"\$PGDATA\" -R -X stream
		echo \"recovery_min_apply_delay = '$RETARD'\" >> \"\$PGDATA/postgresql.auto.conf\"
		exec gosu postgres postgres" >/dev/null
until docker exec "$REPLICA" pg_isready -U postgres -q 2>/dev/null; do sleep 1; done
sleep 1

PRIMAIRE_URL="postgres://postgres:demo@localhost:55440/postgres" \
REPLICA_URL="postgres://postgres:demo@localhost:55441/postgres" \
	go run .
