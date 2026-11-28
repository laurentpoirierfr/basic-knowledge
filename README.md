# Basic Knowledge

Documentation technique sur les connaissances de base, construite avec [Hugo](https://gohugo.io) et le thème [Hugo Book](https://github.com/alex-shpak/hugo-book), présentée comme un livre : un chapitre par domaine, sommaire dans la marge, navigation page précédente / suivante.

Site publié : https://laurentpoirierfr.github.io/basic-knowledge/

## Prérequis

- Hugo **extended** ≥ 0.146
- Go (le thème est chargé comme module Hugo)

## Développement local

```bash
hugo server --buildDrafts
```

Puis ouvrir http://localhost:1313/basic-knowledge/.

## Ajouter du contenu

```bash
hugo new content docs/<partie>/<chapitre>/_index.md      # ouverture du chapitre
hugo new content docs/<partie>/<chapitre>/<page>/index.md
```

Le livre est découpé en parties (`content/docs/donnees/`, `content/docs/echanges/`…).
La numérotation se fait par partie : chapitre `I.3`, page `I.3.2`, annexe `A`.
Un nouveau chapitre prend le numéro suivant dans sa partie, sans renuméroter les autres.

Le `_index.md` d'une partie et d'un chapitre porte `bookCollapseSection: true` :
le menu n'affiche que les titres, et déplie la partie et le chapitre de la page courante.

## Exemples exécutables

Chaque démonstration se relance avec son script `demo.sh` (Docker ou Podman requis) :

- `content/docs/donnees/choix-cle/lecture-recherche/bench.sh` : clés primaires, PostgreSQL 18 ;
- `content/docs/donnees/transactions/isolation/demo.sh` : anomalies de concurrence ;
- `content/docs/donnees/normalisation/mesurer/bench.sh` : normalisé, vue matérialisée, déclencheur ;
- `content/docs/annexes/postgresql/polyvalence/demo.sh` : usages de PostgreSQL ;
- `content/docs/echanges/idempotence/cle/demo.sh` : clé d'idempotence ;
- `exemples/outbox/demo.sh` : double écriture et outbox, programme Go ;
- `exemples/verrouillage/demo.sh` : verrouillage optimiste et pessimiste, API HTTP en Go.

Les programmes Go sont réunis dans un espace de travail (`go.work`) à la racine.

## Mettre à jour le thème

```bash
hugo mod get -u github.com/alex-shpak/hugo-book
hugo mod tidy
```

## Déploiement

Chaque push sur `main` déclenche le workflow `.github/workflows/pages.yml`, qui construit le site et le publie sur GitHub Pages.
