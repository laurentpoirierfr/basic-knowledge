# Articles à rédiger

Ce livre centralise les connaissances de base de la conception de systèmes IT :
modélisation, patterns, stockage, exposition d'API.

Ce fichier n'est pas publié (il est hors de `content/`). Cocher un article quand
il est fusionné dans `develop`. Schémas en SVG, rangés à côté de la page
qui les utilise, avec un style clair et un style sombre.

## En cours

## À faire

Fil rouge : le paiement d'une commande dans la boutique.


### Données et cohérence

- [ ] **Verrouillage optimiste ou pessimiste** : colonne `version`, `FOR UPDATE`, `ETag` / `If-Match`
- [ ] **Normalisation et dénormalisation** : quand dupliquer, vues matérialisées, projections
- [ ] **Supprimer ou historiser** : suppression logique, historique, tables temporelles, RGPD
- [ ] **Le temps et l'argent** : `timestamptz`, fuseaux, date métier ; montants et arrondis
- [ ] **Comment marche un index** : index composite, ordre des colonnes, index couvrant

### Échanges entre systèmes

- [ ] **Synchrone ou asynchrone, commande ou événement** : qui dépend de qui
- [ ] **Faire évoluer une API sans casser ses clients** : compatibilité, versionnement, dépréciation
- [ ] **Les erreurs d'API** : codes HTTP, `problem+json`, erreur métier ou technique

### Architecture

- [ ] **Cohérence forte ou cohérence à terme** : ce qu'on accepte de voir en retard
- [ ] **Saga plutôt que transaction distribuée** : compenser au lieu d'annuler
- [ ] **Architecture hexagonale** : ports et adaptateurs
- [ ] **Découper un système** : couplage, cohésion, contextes délimités, monolithe modulaire
- [ ] **Mettre en cache** : stratégies, invalidation
- [ ] **Authentification et autorisation** : OAuth2, OpenID Connect, pièges des JWT

## Fait

- [x] **Composition et agrégation : du modèle UML au stockage et aux API**
  (chapitre 1, `content/docs/composition-agregation/`)
  - [x] Concept fil rouge : commande en ligne (Commande ◆ Ligne, ◆ Adresse ; Catégorie ◇ Produit)
  - [x] 1.1 En UML : définitions, notation, cycle de vie, agrégat DDD
  - [x] 1.2 Stockage : SQL relationnel vs base document
  - [x] 1.3 Exposition : REST, GraphQL, gRPC
  - [x] Relecture, puis fusion dans `develop`
- [x] **Choisir une clé : technique ou fonctionnelle, UUID ou autre**
  (chapitre 2, `content/docs/choix-cle/`)
  - [x] Fil rouge : la boutique du chapitre 1 (e-mail, EAN, numéro de commande)
  - [x] 2.1 Technique ou fonctionnelle
  - [x] 2.2 Formats : séquence, UUID v4/v7, ULID, Snowflake, ObjectId
  - [x] 2.3 Lecture et recherche, avec mesure PostgreSQL 18 (`bench.sh`)
  - [x] Relecture, puis fusion dans `develop`
- [x] **Transactions et niveaux d'isolation** (chapitre 3, `content/docs/transactions/`)
  - [x] 3.1 Ce qu'est une transaction : ACID dans la boutique
  - [x] 3.2 Les anomalies : vente du dernier article, code promo, rapport
  - [x] 3.3 Niveaux d'isolation et remèdes, avec démonstration PostgreSQL
  - [x] Relecture, puis fusion dans `develop`

- [x] **PostgreSQL, l'outil de ce livre** (chapitre 4, `content/docs/postgresql/`)
  - [x] Pourquoi PostgreSQL : open source, standard, extensible
  - [x] Relationnel et document (`jsonb`) dans la même base
  - [x] Une base, plusieurs usages : plein texte, file de tâches, exclusion, géospatial, vecteurs (démonstration PostgreSQL 18)
  - [x] Limites et quand choisir autre chose
  - [x] Relecture, puis fusion dans `develop`

- [x] **Idempotence et nouvelles tentatives** (chapitre 5, `content/docs/idempotence/`)
  - [x] 5.1 Pourquoi on rejoue : délais, coupures, doubles clics
  - [x] 5.2 Rendre une opération idempotente : naturelle, clé d'idempotence, déduplication
  - [x] 5.3 Rejouer sans aggraver : quoi rejouer, délais, plafond, gigue
  - [x] Relecture, puis fusion dans `develop`

- [x] **Le pattern outbox** (chapitre 6, `content/docs/outbox/`)
  - [x] 6.1 La double écriture : pourquoi base + message échoue
  - [x] 6.2 La table et le relais : ordre, réveil, purge, démonstration Go (`exemples/outbox`)
  - [x] 6.3 Côté consommateur : au moins une fois, déduplication, CDC
  - [x] Relecture, puis fusion dans `develop`
