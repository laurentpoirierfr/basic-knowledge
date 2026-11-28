---
title: "I.2 Choisir une clé"
bookCollapseSection: true
weight: 2
aliases:
  - /docs/choix-cle/
---

# Chapitre I.2 — Choisir une clé

La clé primaire se décide en une ligne, au début d'un projet, et se paie pendant toute sa vie. Elle est recopiée dans chaque clé étrangère, dans chaque index, dans chaque URL et dans chaque message échangé avec d'autres systèmes. En changer plus tard revient à migrer tout cela à la fois.

Ce chapitre pose deux questions. Faut-il une clé tirée du métier ou une clé sans signification ? Et si la clé est technique, quel format choisir : un compteur, un UUID aléatoire, un UUID ordonné dans le temps ? La dernière page mesure ce que ces choix coûtent à la lecture et à la recherche.

## Le fil rouge : la boutique du chapitre I.1

On reprend la [commande en ligne](../composition-agregation/). Elle contient déjà toutes les sortes de clés.

| Objet | Candidats à la clé | Ce qui pose question |
|---|---|---|
| Client | son e-mail | Il est unique, mais il change. |
| Produit | son code EAN, sa référence interne | Tous les produits n'ont pas d'EAN, et un même produit peut en changer. |
| Commande | son numéro lisible, `CMD-2026-000042` | Le client le voit et le cite au téléphone. Son format peut évoluer. |
| Ligne de commande | `(commande_id, numero)` | Une clé composée, qui dépend de son tout. |
| Catégorie | son nom | Il sera renommé un jour. |

## Plan du chapitre

1. [Clé technique ou fonctionnelle](technique-fonctionnelle/) : ce qu'on attend d'une clé primaire, et pourquoi les clés métier déçoivent.
2. [Les formats de clé technique](formats/) : séquence, UUID v4 et v7, ULID, Snowflake, ObjectId.
3. [Lecture et recherche](lecture-recherche/) : ce que coûte chaque format dans un index, mesuré sur PostgreSQL, puis les effets sur la pagination, la recherche et l'exposition.
