---
title: Basic Knowledge
bookToC: false
---

# Basic Knowledge

*Les connaissances de base de la conception de systèmes IT, un chapitre à la fois.*

## Préface

Ce livre rassemble les notions de base de la conception de systèmes IT : modélisation, patterns, stockage des données, exposition d'API.
Chaque chapitre traite un domaine et peut se lire seul ; les pages d'un chapitre
se lisent dans l'ordre, de la plus simple à la plus avancée.

## Table des matières

### Partie I — Données et cohérence

- **I.1** [Composition et agrégation](docs/donnees/composition-agregation/) : du modèle UML au stockage SQL ou document, puis aux API REST, GraphQL et gRPC.
- **I.2** [Choisir une clé](docs/donnees/choix-cle/) : clé technique ou fonctionnelle, séquence ou UUID, et ce que cela coûte à la lecture et à la recherche.
- **I.3** [Transactions et isolation](docs/donnees/transactions/) : ce que garantit vraiment une transaction, les anomalies de concurrence et leurs remèdes, démontrés sur PostgreSQL.
- **I.4** [Verrouillage optimiste ou pessimiste](docs/donnees/verrouillage/) : éviter qu'une modification en écrase une autre entre deux requêtes, avec `ETag`, `If-Match` et verrou d'édition.
- **I.5** [Normalisation et dénormalisation](docs/donnees/normalisation/) : formes normales, copies dérivées, vue matérialisée ou déclencheur, mesurés sur PostgreSQL.
- **I.6** [Supprimer ou historiser](docs/donnees/historisation/) : tracer qui crée, modifie et supprime, suppression logique ou physique, RGPD, table d'historique.
- **I.7** [Le temps et l'argent](docs/donnees/temps-argent/) : instants et dates, fuseaux et heure d'été, montants exacts, arrondis et répartition au centime.
- **I.8** [Comment marche un index](docs/donnees/index/) : l'arbre B, l'ordre des colonnes, index couvrant, partiel ou d'expression, et ce qu'un index coûte, mesurés sur PostgreSQL.
- **I.9** [Migrations de schéma sans interruption](docs/donnees/migrations/) : golang-migrate et ses fichiers SQL embarqués, la file d'attente des verrous, `CONCURRENTLY` et `NOT VALID`, étendre puis contracter, démontrés sur un million de lignes.

### Partie II — Échanges entre systèmes

- **II.1** [Idempotence et rejeux](docs/echanges/idempotence/) : rejouer un paiement sans débiter deux fois, clé d'idempotence, déduplication et stratégie de rejeu.
- **II.2** [Le pattern outbox](docs/echanges/outbox/) : prévenir les autres services sans perdre d'événement, relais, ordre et déduplication, démontré en Go.
- **II.3** [Synchrone ou asynchrone](docs/echanges/sync-async/) : appel ou message, commande ou événement, qui dépend de qui, et ce que coûte chaque choix, simulé en Go.
- **II.4** [Faire évoluer une API](docs/echanges/evolution-api/) : ce qui casse un client, élargir puis restreindre, versionner, déprécier et retirer.
- **II.5** [Les erreurs d'API](docs/echanges/erreurs-api/) : codes HTTP, format `problem+json`, erreurs métier ou techniques, journal et corrélation, gRPC.
- **II.6** [Files de messages en pratique](docs/echanges/files-messages/) : le journal partitionné, l'ordre par clé, les groupes de consommateurs, la position validée et la déduplication, le message empoisonné et la file des messages morts, sur Redpanda avec franz-go et Watermill.
- **II.7** [Pagination et recherche dans une API](docs/echanges/pagination/) : ce que coûte `OFFSET`, la pagination par curseur et son jeton opaque, le tri stable, l'index composite, mesurés sur un million de commandes.

### Partie III — Architecture

- **III.1** [Cohérence forte ou cohérence à terme](docs/architecture/coherence/) : les copies et leur retard, lire ses propres écritures, le théorème CAP sans légende, démontré sur une réplication PostgreSQL.
- **III.2** [Saga plutôt que transaction distribuée](docs/architecture/saga/) : la validation à deux phases et ce qu'elle bloque, compenser au lieu d'annuler, une saga qui résiste aux pannes, démontrée par un orchestrateur Go.
- **III.3** [Architecture hexagonale](docs/architecture/hexagonale/) : le handler qui fait tout, ports et adaptateurs, des règles testées sans base ni HTTP, un test d'architecture, le même scénario sur la mémoire et sur PostgreSQL.
- **III.4** [Découper un système](docs/architecture/decouper/) : ce que coûte une frontière réseau, les contextes délimités, un propriétaire par donnée, des frontières de module que PostgreSQL fait respecter.
- **III.5** [Mettre en cache](docs/architecture/cache/) : les étages de cache, le taux de succès, les stratégies, la donnée périmée, la course lecteur-écrivain et la ruée, démontrés en Go.
- **III.6** [Authentification et autorisation](docs/architecture/authentification/) : 401 et 403, sessions ou jetons, OAuth 2 et OpenID Connect avec PKCE, six jetons face à deux vérificateurs, l'autorisation au niveau de l'objet et la sécurité au niveau des lignes de PostgreSQL.
- **III.7** [Observer un système](docs/architecture/observer/) : les trois signaux, OpenTelemetry en Go, la propagation du contexte de trace, et un vrai collecteur qui filtre et masque.
- **III.8** [Résilience](docs/architecture/resilience/) : un service lent est pire qu'un service arrêté ; délais d'attente, attente exponentielle avec gigue, tempête de tentatives, coupe-circuit, seau à jetons, cloisons, démontrés en Go.
- **III.9** [Tester un système](docs/architecture/tests/) : tests pilotés par table, le faux qui ment et la suite commune, PostgreSQL en conteneur jetable avec testcontainers, tests de contrat entre la boutique et le paiement.

### Annexes

- **A** [PostgreSQL, l'outil de ce livre](docs/annexes/postgresql/) : relationnel et document dans la même base, recherche, files de tâches, extensions, et ses limites.
- **B** [Conventions de nommage](docs/annexes/nommage/) : tables, colonnes, URL, champs, messages, code et outillage ; du modèle UML aux ressources REST ; expressions régulières et conversions en Go.

Le sommaire est toujours visible dans la marge de gauche : un clic sur une partie l'ouvre, et les liens
en bas de page mènent au chapitre précédent ou suivant.
