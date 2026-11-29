#!/usr/bin/env bash
# Démonstration du chapitre II.6 : files de messages en pratique, avec un
# courtier Redpanda (protocole Kafka) et le client Go franz-go.
#   ./demo.sh
# Nécessite docker (ou podman) et Go. Le conteneur est supprimé à la fin.
set -euo pipefail
cd "$(dirname "$0")"

IMAGE=docker.io/redpandadata/redpanda:v25.2.4
NOM=demo-files-messages
docker rm -f "$NOM" >/dev/null 2>&1 || true
trap 'docker rm -f "$NOM" >/dev/null 2>&1 || true' EXIT
docker run -d --name "$NOM" -p 19092:19092 "$IMAGE" \
	redpanda start --mode dev-container --smp 1 --overprovisioned \
	--kafka-addr 0.0.0.0:19092 --advertise-kafka-addr localhost:19092 >/dev/null
until docker exec "$NOM" rpk cluster health 2>/dev/null | grep -q 'Healthy:.*true'; do sleep 1; done

COURTIER=localhost:19092 go run .
