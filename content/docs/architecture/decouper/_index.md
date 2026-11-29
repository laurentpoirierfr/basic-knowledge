---
title: "III.4 Découper un système"
bookCollapseSection: true
weight: 4
---

# Chapitre III.4 — Découper un système

Les chapitres précédents ont supposé la boutique déjà découpée : un réplica ([III.1](../coherence/)), des services reliés par une saga ([III.2](../saga/)), un domaine entouré d'adaptateurs ([III.3](../hexagonale/)). Ce chapitre remonte d'un cran : **faut-il découper, où, et comment**, sans payer le prix des services avant d'en avoir besoin.

## Le fil rouge : la boutique grandit

Une équipe est devenue trois : catalogue, stock et livraison, commande et paiement. Elles se marchent sur les pieds dans le même code et dans la même table `produit`. La tentation est de passer aux microservices. La démonstration mesure ce que cela coûte, et montre une étape intermédiaire :

| Ce que montre la démonstration | Résultat |
|---|---|
| Un appel au module catalogue, en mémoire puis par HTTP sur la même machine | environ 10 ns contre environ 80 µs : plusieurs milliers de fois plus |
| Une commande qui dépend de 1, 3, 5 ou 8 services disponibles à 99 % | 99 %, 97 %, 95 %, 92 % de commandes réussies |
| Un rôle PostgreSQL par module | le module commande ne peut ni lire, ni joindre, ni modifier les tables du stock ; il passe par l'API du stock |

## Plan du chapitre

1. [Monolithe, modules, services](monolithe-services/) : ce que coûte une frontière réseau, et le monolithe modulaire.
2. [Où couper](ou-couper/) : selon le métier, par contextes délimités, avec un seul propriétaire par donnée.
3. [Couper sans tout casser](frontieres/) : des frontières vérifiées, une API par module, puis l'extraction progressive.
