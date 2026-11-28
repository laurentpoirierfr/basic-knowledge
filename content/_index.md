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

1. [Composition et agrégation](docs/donnees/composition-agregation/) : du modèle UML au stockage SQL ou document, puis aux API REST, GraphQL et gRPC.
2. [Choisir une clé](docs/donnees/choix-cle/) : clé technique ou fonctionnelle, séquence ou UUID, et ce que cela coûte à la lecture et à la recherche.
3. [Transactions et isolation](docs/donnees/transactions/) : ce que garantit vraiment une transaction, les anomalies de concurrence et leurs remèdes, démontrés sur PostgreSQL.
4. [Verrouillage optimiste ou pessimiste](docs/donnees/verrouillage/) : éviter qu'une modification en écrase une autre entre deux requêtes, avec `ETag`, `If-Match` et verrou d'édition.
5. [Normalisation et dénormalisation](docs/donnees/normalisation/) : formes normales, copies dérivées, vue matérialisée ou déclencheur, mesurés sur PostgreSQL.

### Partie II — Échanges entre systèmes

6. [Idempotence et rejeux](docs/echanges/idempotence/) : rejouer un paiement sans débiter deux fois, clé d'idempotence, déduplication et stratégie de rejeu.
7. [Le pattern outbox](docs/echanges/outbox/) : prévenir les autres services sans perdre d'événement, relais, ordre et déduplication, démontré en Go.

### Annexes

A. [PostgreSQL, l'outil de ce livre](docs/annexes/postgresql/) : relationnel et document dans la même base, recherche, files de tâches, extensions, et ses limites.

Le sommaire est toujours visible dans la marge de gauche : un clic sur une partie l'ouvre, et les liens
en bas de page mènent au chapitre précédent ou suivant.
