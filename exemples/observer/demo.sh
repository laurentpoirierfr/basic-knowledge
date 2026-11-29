#!/usr/bin/env bash
# Démonstration du chapitre III.7 : observer un système avec OpenTelemetry.
# Un collecteur OpenTelemetry tourne dans un conteneur, avec collecteur.yaml ;
# le programme Go lui envoie traces, journaux et métriques, puis relit les
# fichiers qu'il a écrits.
#   ./demo.sh
# Nécessite docker (ou podman) et Go. Le conteneur est supprimé à la fin.
set -euo pipefail
cd "$(dirname "$0")"

IMAGE=docker.io/otel/opentelemetry-collector-contrib:0.166.0
NOM=demo-observer
docker rm -f "$NOM" >/dev/null 2>&1 || true
SORTIE=$(mktemp -d)
chmod 777 "$SORTIE"   # le collecteur écrit sous un autre utilisateur
trap 'docker rm -f "$NOM" >/dev/null 2>&1 || true; rm -rf "$SORTIE"' EXIT

docker run -d --name "$NOM" -p 54317:4317 \
	-v "$PWD/collecteur.yaml:/etc/otelcol-contrib/config.yaml:ro,Z" \
	-v "$SORTIE:/sortie:Z" "$IMAGE" >/dev/null
# Le collecteur est prêt quand il annonce écouter.
for _ in $(seq 30); do
	docker logs "$NOM" 2>&1 | grep -q 'Everything is ready' && break
	sleep 1
done

OTLP_ADRESSE=localhost:54317 SORTIE="$SORTIE" go run .
