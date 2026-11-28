---
title: Basic Knowledge
bookToC: false
---

<p style="text-align:center"><img src="couverture.svg" alt="Couverture du livre Basic Knowledge" width="320"></p>

# Basic Knowledge

*Les connaissances de base de la conception de systèmes IT, un chapitre à la fois.*

## Préface

Ce livre rassemble les notions de base de la conception de systèmes IT : modélisation, patterns, stockage des données, exposition d'API.
Chaque chapitre traite un domaine et peut se lire seul ; les pages d'un chapitre
se lisent dans l'ordre, de la plus simple à la plus avancée.

## Table des matières

1. [Composition et agrégation](docs/composition-agregation/) : du modèle UML au stockage SQL ou document, puis aux API REST, GraphQL et gRPC.
2. [Choisir une clé](docs/choix-cle/) : clé technique ou fonctionnelle, séquence ou UUID, et ce que cela coûte à la lecture et à la recherche.
3. [Transactions et isolation](docs/transactions/) : ce que garantit vraiment une transaction, les anomalies de concurrence et leurs remèdes, démontrés sur PostgreSQL.
4. [PostgreSQL, l'outil de ce livre](docs/postgresql/) : relationnel et document dans la même base, recherche, files de tâches, extensions, et ses limites.
5. [Idempotence et rejeux](docs/idempotence/) : rejouer un paiement sans débiter deux fois, clé d'idempotence, déduplication et stratégie de rejeu.
6. [Le pattern outbox](docs/outbox/) : prévenir les autres services sans perdre d'événement, relais, ordre et déduplication, démontré en Go.

Le sommaire complet est toujours visible dans la marge de gauche, et les liens
en bas de page mènent au chapitre précédent ou suivant.
