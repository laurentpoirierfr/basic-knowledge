# Articles à rédiger

Ce livre centralise les connaissances de base de la conception de systèmes IT :
modélisation, patterns, stockage, exposition d'API.

Ce fichier n'est pas publié (il est hors de `content/`). Cocher un article quand
il est fusionné dans `develop`. Schémas en SVG, rangés à côté de la page
qui les utilise, avec un style clair et un style sombre.

## En cours

- [x] **Choisir une clé : technique ou fonctionnelle, UUID ou autre**
  (chapitre 2, `content/docs/choix-cle/`)
  - [x] Fil rouge : la boutique du chapitre 1 (e-mail, EAN, numéro de commande)
  - [x] 2.1 Technique ou fonctionnelle
  - [x] 2.2 Formats : séquence, UUID v4/v7, ULID, Snowflake, ObjectId
  - [x] 2.3 Lecture et recherche, avec mesure PostgreSQL 18 (`bench.sh`)
  - [x] Relecture, puis fusion dans `develop`

## À faire

## Fait

- [x] **Composition et agrégation : du modèle UML au stockage et aux API**
  (chapitre 1, `content/docs/composition-agregation/`)
  - [x] Concept fil rouge : commande en ligne (Commande ◆ Ligne, ◆ Adresse ; Catégorie ◇ Produit)
  - [x] 1.1 En UML : définitions, notation, cycle de vie, agrégat DDD
  - [x] 1.2 Stockage : SQL relationnel vs base document
  - [x] 1.3 Exposition : REST, GraphQL, gRPC
  - [x] Relecture, puis fusion dans `develop`
