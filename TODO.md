# Articles à rédiger

Ce livre centralise les connaissances de base de la conception de systèmes IT :
modélisation, patterns, stockage, exposition d'API.

Ce fichier n'est pas publié (il est hors de `content/`). Cocher un article quand
il est fusionné dans `develop`. Schémas en SVG, rangés à côté de la page
qui les utilise, avec un style clair et un style sombre.

## En cours

## À faire

- [ ] **Choisir une clé : technique ou fonctionnelle, UUID ou autre**
  - [ ] Plan et fil rouge à valider
  - [ ] Conséquences sur la lecture et la recherche

## Fait

- [x] **Composition et agrégation : du modèle UML au stockage et aux API**
  (chapitre 1, `content/docs/composition-agregation/`)
  - [x] Concept fil rouge : commande en ligne (Commande ◆ Ligne, ◆ Adresse ; Catégorie ◇ Produit)
  - [x] 1.1 En UML : définitions, notation, cycle de vie, agrégat DDD
  - [x] 1.2 Stockage : SQL relationnel vs base document
  - [x] 1.3 Exposition : REST, GraphQL, gRPC
  - [x] Relecture, puis fusion dans `develop`
