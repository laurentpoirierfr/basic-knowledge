#!/usr/bin/env bash
# Démonstration du chapitre III.9 : tester un système.
#   1. les tests du domaine, pilotés par table ;
#   2. la suite du dépôt contre un faux fidèle, un faux naïf, et un vrai
#      PostgreSQL 18 démarré par testcontainers ;
#   3. le contrat boutique → paiement, côté consommateur et côté fournisseur ;
#   4. le même contrat quand le paiement renomme un champ ;
#   5. ce que coûte chaque étage.
#   ./demo.sh
# Nécessite Go et docker (ou podman, dont le socket est alors utilisé).
# Les échecs des sections 2 et 4 sont voulus.
set -uo pipefail
cd "$(dirname "$0")"

if [ -z "${DOCKER_HOST:-}" ] && [ -S "${XDG_RUNTIME_DIR:-}/podman/podman.sock" ]; then
	export DOCKER_HOST="unix://$XDG_RUNTIME_DIR/podman/podman.sock"
	export TESTCONTAINERS_RYUK_DISABLED=true
fi
MOTEUR=$(command -v docker || command -v podman)
nettoyer() { $MOTEUR ps -aq --filter label=basic-knowledge=tests | xargs -r $MOTEUR rm -f >/dev/null 2>&1; }
trap nettoyer EXIT

DUREES=$(mktemp)
# tester lance go test et ne garde que les verdicts et les messages d'échec,
# sans les durées ; il note la durée d'exécution de chaque paquet à part.
tester() {
	go test -count=1 -v "$@" 2>&1 | tee -a "$DUREES" \
		| grep -E '^\s*(--- (PASS|FAIL|SKIP)|ok|FAIL|\S+_test\.go:[0-9]+: (contrat|erreur|la commande|le faux))' \
		| sed -E 's/ \([0-9.]+s\)$//; s/\t[0-9.]+s$//; s|github.com/laurentpoirierfr/basic-knowledge/exemples/tests/||'
}

echo "=== 1. Le domaine : un test piloté par table"
tester ./commande
echo
echo "=== 2. La même suite contre trois dépôts : faux fidèle, faux naïf, PostgreSQL"
FAUX_NAIF=1 tester ./depot
echo
echo "=== 3. Le contrat boutique → paiement"
tester ./boutique ./paiement
echo
echo "=== 4. Le paiement renomme « statut » en « etat »"
PAIEMENT_V2=1 tester ./boutique ./paiement
echo
echo "=== 5. Ce que coûte chaque étage (durées arrondies, variables d'une machine à l'autre)"
awk '
	/^--- (PASS|FAIL): TestCalculer /       { gsub(/[()s]/, "", $4); u = $4 }
	/^--- (PASS|FAIL): TestMemoire /        { gsub(/[()s]/, "", $4); m = $4 }
	/^--- (PASS|FAIL): TestPostgres /       { gsub(/[()s]/, "", $4); p = $4 }
	/^--- (PASS|FAIL): TestContratBoutique / { gsub(/[()s]/, "", $4); c = $4 }
	END {
		printf "domaine (6 cas)                       : %s s\n", (u+0 < 0.01 ? "moins de 0,01" : u)
		printf "dépôt en mémoire (4 cas)              : %s s\n", (m+0 < 0.01 ? "moins de 0,01" : m)
		printf "contrat côté fournisseur (2 cas)      : %s s\n", (c+0 < 0.01 ? "moins de 0,01" : c)
		printf "dépôt PostgreSQL en conteneur (4 cas) : environ %.0f s, démarrage du conteneur compris\n", p+0
	}' "$DUREES"
rm -f "$DUREES"
