---
title: "I.8 Comment marche un index"
bookCollapseSection: true
weight: 8
---

# Chapitre I.8 — Comment marche un index

Les chapitres précédents ont souvent conclu « avec un index, c'est rapide ». Ce chapitre ouvre la boîte : ce qu'est un index, pourquoi l'ordre de ses colonnes change tout, quand PostgreSQL l'ignore à raison, et ce qu'il coûte. Savoir lire un plan d'exécution permet ensuite de choisir ses index au lieu de les empiler.

## Le fil rouge : quatre requêtes de la boutique

| Requête | Écran |
|---|---|
| Les 10 dernières commandes d'un client | « Mes commandes », côté client |
| Les 20 commandes en attente les plus anciennes | la file de traitement du back-office |
| Le client dont l'e-mail est `client4242@exemple.fr`, quelle que soit la casse | la recherche du service client |
| Les commandes du 28 novembre | le rapport du jour |

Un banc d'essai sur PostgreSQL 18, avec 2 millions de commandes (178 Mo), mesure chacune avec et sans le bon index :

| Requête | Sans le bon index | Avec le bon index |
|---|---|---|
| Les 10 dernières commandes d'un client | 22 728 pages, 82 ms | 13 pages, 0,01 ms |
| La même, index aux colonnes inversées | 4 267 pages, 19 ms | |
| La file d'attente | 13 295 pages (index complet sur le statut) | 22 pages (index partiel de 456 Ko) |
| La recherche par e-mail sans la casse | 22 728 pages, 671 ms | 4 pages |
| Insérer 100 000 commandes | 270 ms avec 1 index | 2 211 ms avec 7 index |

## Plan du chapitre

1. [Ce qu'est un index](btree/) : l'arbre B, le chemin d'une recherche, et les façons de lire une table.
2. [L'index composite](composite/) : l'ordre des colonnes, l'égalité d'abord, et le *skip scan* de PostgreSQL 18.
3. [Couvrant, partiel, d'expression](usages/) : les index spécialisés, pourquoi un index n'est pas utilisé, et ce qu'il coûte.
