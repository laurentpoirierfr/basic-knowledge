---
title: "B.4 Code et outillage"
weight: 4
---

# B.4 Code et outillage

Au-delà du code, une application est faite de noms que des outils interprètent : variables d'environnement, ressources Kubernetes, images de conteneur, métriques, versions, branches. Beaucoup de ces règles ne sont pas des préférences, mais des **contraintes** : un nom Kubernetes en majuscules est refusé, une version mal formée trompe les outils de dépendances.

## Go

| Concept | Convention | Exemple | Expression régulière |
|---|---|---|---|
| Paquet | minuscules, un mot, sans soulignement | `catalogue` | `^[a-z][a-z0-9]*$` |
| Identifiant exporté | `MixedCaps`, sigles en majuscules | `CommandeID`, `HTTPClient` | `^[A-Z][A-Za-z0-9]*$` |
| Identifiant non exporté | `mixedCaps` | `commandeID` | |
| Variable d'erreur | `Err<Nom>` | `ErrRuptureDeStock` | `^Err[A-Z][A-Za-z0-9]*$` |
| Fichier | `snake_case.go`, `_test.go` pour les tests | `ligne_commande_test.go` | `^[a-z][a-z0-9]*(_[a-z0-9]+)*\.go$` |

Quelques règles de *Effective Go* et des *Go Code Review Comments* :

- **Le nom du paquet fait partie du nom.** `catalogue.Produit`, pas `catalogue.CatalogueProduit` ; `http.Client`, pas `http.HTTPClient`.
- **Les sigles gardent leur casse** : `CommandeID`, `URL`, `HTTPClient`, jamais `CommandeId` ou `Url`. C'est la seule différence notable avec le `camelCase` du JSON, où l'usage traite le sigle comme un mot (`commandeId`), comme le recommandent les guides de conception d'API de Google. La balise fait le lien : `` CommandeID string `json:"commandeId"` ``.
- **Une interface à une méthode se nomme par la méthode et le suffixe `-er`** : `Lecteur` pour `Lire`, comme `io.Reader` pour `Read`.
- **Un récepteur court et constant** : `func (c *Commande) Payer()`, pas `this` ni `self`.

## Configuration et déploiement

| Concept | Convention | Exemple | Expression régulière | Source |
|---|---|---|---|---|
| Variable d'environnement | `SCREAMING_SNAKE_CASE` | `DATABASE_URL` | `^[A-Z][A-Z0-9]*(_[A-Z0-9]+)*$` | POSIX |
| Nom Kubernetes (label DNS-1123) | minuscules, chiffres, tirets ; 63 au plus | `boutique-api` | `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` | Kubernetes |
| Dépôt d'image | composants en minuscules | `laurentpoirierfr/boutique-api` | `^[a-z0-9]+((\.\|_\|__\|-+)[a-z0-9]+)*(/[a-z0-9]+((\.\|_\|__\|-+)[a-z0-9]+)*)*$` | OCI Distribution |
| Tag d'image | 128 caractères au plus | `v1.4.0` | `^[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}$` | OCI Distribution |
| Compartiment S3 | minuscules, chiffres, points, tirets ; 3 à 63 | `boutique-factures-prod` | `^[a-z0-9][a-z0-9.-]{1,61}[a-z0-9]$` | AWS |

Une variable d'environnement se **préfixe par l'application** quand plusieurs se partagent un environnement : `BOUTIQUE_DATABASE_URL`. Les variables d'outils standard gardent leur nom (`OTEL_SERVICE_NAME`, `PGHOST`). Une image de conteneur ne se publie jamais sous `latest` seul : le tag d'une version (`v1.4.0`) dit exactement ce qui tourne.

## Métriques

Prometheus fixe des règles précises :

| Règle | Exemple |
|---|---|
| `snake_case`, préfixé par l'application | `boutique_commandes_payees_total` |
| un compteur se termine par `_total` | `http_requests_total` |
| l'unité de base en suffixe : secondes, octets, ratio | `http_request_duration_seconds`, `boutique_cache_hit_ratio` |
| jamais d'unité dérivée | `_seconds`, pas `_ms` ; `_bytes`, pas `_kb` |
| les dimensions dans les étiquettes, pas dans le nom | `http_requests_total{method="POST", route="/commandes"}` |

Expression régulière de la convention (plus stricte que la grammaire de Prometheus, qui accepte toute suite de lettres, chiffres, `_` et `:`) :

```text
^[a-z][a-z0-9]*(_[a-z0-9]+)*_(total|seconds|bytes|ratio|info)$
```

## Versions et git

| Concept | Convention | Exemple | Source |
|---|---|---|---|
| Version | SemVer 2.0.0 : `MAJEURE.MINEURE.CORRECTIVE` | `1.4.0-rc.1` | semver.org |
| Tag git de version | `v` suivi de la version | `v0.12.0` | usage de Go et de git flow |
| Branche | `feature/` ou `bugfix/` en `kebab-case` ; `release/` ou `hotfix/` et une version | `feature/evolution-api`, `hotfix/v0.11.1` | git flow |
| Titre de commit, variante | Conventional Commits, 72 caractères au plus | `feat(commande): ajoute la devise` | conventionalcommits.org |

L'expression régulière officielle de SemVer, proposée par semver.org :

```text
^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-((?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?(?:\+([0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$
```

Conventional Commits est une convention parmi d'autres : elle permet de générer un journal des changements et de choisir automatiquement la prochaine version. Ce livre écrit ses titres de commit en français, à l'indicatif (« Ajoute le chapitre… »), ce qui est aussi une convention, pourvu qu'elle soit la même pour tous.
