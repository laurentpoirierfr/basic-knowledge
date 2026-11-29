#!/usr/bin/env bash
# Démonstration du chapitre III.8 : résilience.
#   ./demo.sh
# Nécessite Go. Aucune base ni conteneur : les services sont des serveurs HTTP
# locaux, et les parties 4 et 5 avancent une horloge simulée.
set -euo pipefail
cd "$(dirname "$0")"
go run .
