#!/usr/bin/env bash
# Démonstration Go du chapitre I.7 (l'argent). Aucun conteneur : tout se passe en mémoire.
#   ./demo.sh
set -euo pipefail
cd "$(dirname "$0")"
go run .
