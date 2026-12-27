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

## Livre PDF

Le livre se télécharge en PDF, au rendu du site :
https://laurentpoirierfr.github.io/basic-knowledge/basic-knowledge.pdf

Le workflow de publication le construit à chaque mise à jour du site. Pour le
construire localement (Docker ou Podman requis) :

```bash
pdf/construit.sh /tmp/basic-knowledge.pdf
```

Hugo, dans l'environnement `pdf` (`config/pdf/hugo.yaml`), met tout le livre sur
une page (`layouts/home.livre.html`), que [Paged.js](https://pagedjs.org) pagine
selon `assets/styles/livre.css` et que Chromium imprime (`pdf/imprime.js`). Le
livre est composé en Source Serif 4, Source Sans 3 et Go Mono, avec DejaVu Sans
pour quelques symboles ; les polices et leurs licences sont dans `pdf/polices/`.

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
- `content/docs/donnees/historisation/historiser/demo.sh` : traces, suppression logique et physique, historique ;
- `content/docs/donnees/temps-argent/fuseaux/demo.sh` : instants, fuseaux, heure d'été, `float8` et `numeric` ;
- `content/docs/donnees/index/usages/bench.sh` : index, ordre des colonnes, couvrant, partiel, coût à l'écriture ;
- `exemples/jsonb/demo.sh` : table `(id, data jsonb)`, index et requêtes, code Go généré par sqlc (`generer.sh`) ;
- `exemples/sync-async` : 10 000 paiements simulés, synchrone ou asynchrone (`go run .`, sans conteneur) ;
- `exemples/evolution-api` : réponses modifiées lues par un client tolérant et un client strict (`go run .`) ;
- `exemples/nommage` : conventions de nommage, expressions régulières et conversions testées (`go test ./...`), contrôle SQL (`controle.sql`) ;
- `exemples/erreurs-api` : erreurs métier et techniques traduites en `problem+json` (`go run .`) ;
- `exemples/pagination/demo.sh` : OFFSET ou curseur sur un million de lignes, doublons, tri stable, index composite, API à jeton ;
- `exemples/files-messages/demo.sh` : Redpanda, partitions et clés, groupes de consommateurs, au moins une fois, message empoisonné avec Watermill ;
- `exemples/migrations/demo.sh` : golang-migrate, index CONCURRENTLY, contrainte NOT VALID, file d'attente des verrous et lock_timeout, état dirty, étendre puis contracter ;
- `exemples/tests/demo.sh` : tests pilotés par table, suite commune du dépôt (faux fidèle, faux naïf, PostgreSQL par testcontainers), tests de contrat ;
- `exemples/resilience/demo.sh` : délais d'attente, nouvelles tentatives, tempête, coupe-circuit, limitation de débit ;
- `exemples/observer/demo.sh` : deux services Go instrumentés avec OpenTelemetry, un collecteur qui filtre et masque, traces, journaux et métriques reliés ;
- `exemples/authentification/demo.sh` : JWT lisibles, vérificateur naïf ou correct, autorisation au niveau de l'objet, sécurité au niveau des lignes ;
- `exemples/cache/demo.sh` : taux de succès d'un cache LRU, donnée périmée, course lecteur-écrivain, ruée et singleflight ;
- `exemples/decouper/demo.sh` : coût d'un appel réseau, disponibilité composée, frontières de module par rôles PostgreSQL ;
- `exemples/hexagonale/demo.sh` : ports et adaptateurs, tests du domaine, test d'architecture, mémoire et PostgreSQL ;
- `exemples/saga/demo.sh` : validation à deux phases bloquée, saga orchestrée, compensations, reprise après panne ;
- `exemples/coherence/demo.sh` : réplication PostgreSQL 18 avec retard, lire ses propres écritures, jeton LSN ;
- `exemples/argent/demo.sh` : montants en centimes, arrondis, TVA et répartition, programme Go sans conteneur ;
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

## Soutenir

Ce livre est gratuit. S'il vous a été utile, vous pouvez offrir un café à
l'auteur : <https://buymeacoffee.com/laurentpoirierfr>.

<a href="https://buymeacoffee.com/laurentpoirierfr"><img src="static/soutenir/bmc_qr.png" alt="QR code vers buymeacoffee.com/laurentpoirierfr" width="160"></a>

## Licence

© 2026 Laurent Poirier. Le livre (textes, schémas, site, PDF) est sous
licence [CC BY-NC-ND 4.0](https://creativecommons.org/licenses/by-nc-nd/4.0/deed.fr) :
lecture et partage libres en citant l'auteur, mais **aucun usage commercial ni
version modifiée sans autorisation de l'auteur**. Le code est sous licence MIT.
Détails dans [`LICENSE.md`](LICENSE.md).
