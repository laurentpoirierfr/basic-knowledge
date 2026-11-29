#!/usr/bin/env bash
# Régénère le code Go de internal/db à partir de schema.sql et requetes.sql.
# Nécessite docker (ou podman) : sqlc tourne dans son image officielle.
set -euo pipefail
cd "$(dirname "$0")"
utilisateur="--user $(id -u):$(id -g)"
docker --version 2>/dev/null | grep -qi podman && utilisateur="--userns=keep-id"
docker run --rm --volume "$PWD:/src" --workdir /src $utilisateur docker.io/sqlc/sqlc:1.31.1 generate
