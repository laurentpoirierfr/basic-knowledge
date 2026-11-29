---
title: "II.7 Pagination et recherche"
bookCollapseSection: true
weight: 7
---

# Chapitre II.7 — Pagination et recherche dans une API

Aucune API ne renvoie un million de commandes d'un coup : elle les découpe en **pages**. La façon de découper semble un détail d'interface ; elle décide pourtant du coût de chaque page pour la base, et de ce que voit le client quand les données changent pendant qu'il les parcourt.

## Le fil rouge : « Mes commandes », un million de lignes plus tard

La boutique a un million de commandes. L'écran du service client liste les plus récentes d'abord, vingt par page, et permet de filtrer par client. La démonstration compare, sur PostgreSQL 18, la pagination par **décalage** (`OFFSET`) et par **curseur**, en lisant dans `EXPLAIN ANALYZE` le nombre de lignes réellement parcourues :

| Ce que montre la démonstration | Résultat |
|---|---|
| La page 50 000 avec `OFFSET` | 1 000 000 de lignes lues, environ 200 ms |
| La même page avec un curseur | 20 lignes lues, moins de 1 ms |
| Une commande arrive entre deux pages | `OFFSET` : une commande en double ; curseur : aucune |
| Un curseur sur une date seule, avec des dates égales | 48 commandes parcourues sur 50 |
| Les 20 dernières commandes d'un client | 99 959 lignes lues avec l'index du tri seul ; 20 avec un index composite |
| Une API Go avec un jeton `suivant` | 200 commandes en 4 pages ; un jeton invalide renvoie `400` |

## Plan du chapitre

1. [La pagination par décalage](decalage/) : ce que coûte `OFFSET`, et les lignes répétées ou sautées.
2. [La pagination par curseur](curseur/) : reprendre après la dernière ligne vue, un tri stable, un jeton opaque.
3. [Filtres, tri et index](filtres/) : l'index composite, et une API qui pagine par jeton.
