---
title: "A. PostgreSQL, l'outil de ce livre"
bookCollapseSection: true
weight: 1
aliases:
  - /docs/postgresql/
---

# Annexe A — PostgreSQL, l'outil de ce livre

Toutes les démonstrations de ce livre tournent sur PostgreSQL : le banc d'essai des clés du chapitre I.2, les anomalies de concurrence du chapitre I.3. Ce n'est pas un hasard. PostgreSQL est devenu la base open source de référence, et il couvre aujourd'hui des usages qui demandaient autrefois chacun leur outil : le relationnel, bien sûr, mais aussi le document, la recherche plein texte, les files de tâches, le géospatial ou les vecteurs.

Cette annexe explique pourquoi l'équipe peut partir de PostgreSQL par défaut, ce qu'il sait faire au-delà des tables, et à quel moment il faut, malgré tout, choisir autre chose.

## Plan de l'annexe

1. [Pourquoi PostgreSQL](pourquoi/) : une licence libre sans propriétaire unique, la rigueur du standard, l'extensibilité.
2. [Relationnel et document](relationnel-document/) : `jsonb` dans la même base que les tables, et comment répartir les données entre les deux.
3. [Une base, plusieurs usages](polyvalence/) : recherche plein texte, file de tâches, contraintes d'exclusion, géospatial, vecteurs, séries temporelles. Chaque usage natif est démontré sur PostgreSQL 18.
4. [Limites](limites/) : ce que PostgreSQL fait mal, et quand un autre outil se justifie.
5. [Le `jsonb` en pratique](jsonb/) : une table `(id, data jsonb)`, des index sur les propriétés du document, des requêtes filtrées et leurs plans.
6. [Le `jsonb` en Go avec sqlc](jsonb-go/) : les requêtes en SQL, le code Go généré, et le document décodé dans une structure.
