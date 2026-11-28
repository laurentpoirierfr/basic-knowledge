---
title: "I.4 Verrouillage optimiste ou pessimiste"
bookCollapseSection: true
weight: 4
aliases:
  - /docs/verrouillage/
---

# Chapitre I.4 — Verrouillage optimiste ou pessimiste

Le [chapitre I.3](../transactions/) a traité les conflits entre transactions qui durent quelques millisecondes. Mais une modification humaine dure des minutes : on ouvre une fiche, on la lit, on la corrige, puis on enregistre. Entre la lecture et l'écriture, il y a deux requêtes HTTP distinctes, et aucune transaction ne peut couvrir l'intervalle.

Ce chapitre présente les deux familles de réponses. Le **verrouillage optimiste** laisse chacun travailler et détecte le conflit au moment d'enregistrer. Le **verrouillage pessimiste** réserve la donnée avant de la modifier, et fait attendre les autres.

## Le fil rouge : le back-office

Alice et Bob administrent le catalogue de la boutique. À quelques minutes d'intervalle, ils ouvrent la même fiche : le moulin à café manuel. Bob en corrige la description, Alice en baisse le prix. Chacun enregistre.

Une démonstration en Go accompagne le chapitre : une petite API HTTP adossée à PostgreSQL, et les deux administrateurs qui l'appellent. Elle rejoue trois scénarios, sans contrôle, en verrouillage optimiste et en verrouillage pessimiste. Le programme est dans [`exemples/verrouillage`](https://github.com/laurentpoirierfr/basic-knowledge/tree/main/exemples/verrouillage).

## Plan du chapitre

1. [La mise à jour perdue entre deux requêtes](probleme/) : pourquoi les remèdes du chapitre I.3 ne suffisent plus.
2. [Le verrouillage optimiste](optimiste/) : une colonne `version`, et sa traduction HTTP avec `ETag` et `If-Match`.
3. [Le verrouillage pessimiste, et que choisir](pessimiste/) : `FOR UPDATE`, le verrou d'édition avec expiration, et un tableau de décision.
