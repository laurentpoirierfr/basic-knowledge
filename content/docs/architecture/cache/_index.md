---
title: "III.5 Mettre en cache"
bookCollapseSection: true
weight: 5
---

# Chapitre III.5 — Mettre en cache

Un cache garde près de soi une copie d'une donnée lente à obtenir. C'est l'optimisation la plus efficace qui soit, et l'une des plus traîtres : une copie peut être périmée ([chapitre III.1](../coherence/)), et invalider au bon moment est réputé l'un des deux problèmes difficiles de l'informatique.

## Le fil rouge : les fiches produit

La fiche produit est la page la plus consultée de la boutique, et quelques produits concentrent l'essentiel des visites. Chaque affichage lit le produit dans PostgreSQL. La démonstration y ajoute un cache en mémoire, écrit en Go, et mesure ce qu'il apporte et ce qu'il casse :

| Ce que montre la démonstration | Résultat |
|---|---|
| 20 000 lectures, 1 000 produits, cache LRU de 0, 10, 100 ou 1 000 entrées | 0 %, 30 %, 67 %, 95 % de succès ; 20 000 requêtes à la base réduites à 950 |
| Un prix modifié en base, sans toucher au cache | l'ancien prix servi jusqu'à l'expiration de l'entrée |
| Une lecture et une écriture qui se croisent | l'ancien prix réinstallé dans le cache après l'invalidation ; avec un numéro de version, il est refusé |
| 100 lectures simultanées d'une entrée absente | 100 requêtes à la base ; avec `singleflight`, une seule |

## Plan du chapitre

1. [Pourquoi et où](pourquoi/) : les étages de cache, le taux de succès, la capacité.
2. [Les stratégies](strategies/) : lecture paresseuse, écriture au travers, durée de vie, cache HTTP.
3. [Invalider sans se tromper](invalider/) : la donnée périmée, la course, la ruée.
