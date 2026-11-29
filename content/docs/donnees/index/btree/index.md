---
title: "I.8.1 Ce qu'est un index"
weight: 1
---

# I.8.1 Ce qu'est un index

Une table PostgreSQL est un tas (*heap*) : les lignes y sont rangées dans l'ordre où elles ont été écrites, sur des pages de 8 Ko. Pour trouver les commandes du client 4242 sans index, il n'y a qu'une solution : lire toutes les pages. Sur 2 millions de commandes, cela fait 22 728 pages et 82 ms, pour en garder une vingtaine de lignes.

Un **index** est une copie triée d'une ou plusieurs colonnes, où chaque entrée pointe vers sa ligne dans la table. Comme l'index d'un livre : on cherche le mot, on obtient le numéro de page.

## L'arbre B

L'index par défaut de PostgreSQL est un **arbre B** (*B-tree*). Ses pages forment un arbre équilibré : la racine et les pages intermédiaires orientent la recherche, les **feuilles** contiennent toutes les valeurs, triées, chacune avec l'adresse de sa ligne (numéro de page, position dans la page). Les feuilles sont chaînées entre elles, dans l'ordre.

![Recherche du client 4242 : de la racine à une feuille en trois pages, puis vers les lignes de la table](recherche.svg)

L'arbre est large et peu profond. L'index `(client_id, passee_le)` du banc d'essai occupe 7 703 pages, mais n'a que **deux niveaux sous la racine** : trois pages suffisent pour atteindre n'importe quelle valeur parmi 2 millions. Doubler la table n'ajoute, au pire, qu'un niveau.

Le tri sert trois usages à la fois :

- **l'égalité** : `client_id = 4242`, en descendant l'arbre ;
- **l'intervalle** : `passee_le >= '2026-11-28'`, en descendant jusqu'au début de l'intervalle, puis en suivant les feuilles chaînées ;
- **le tri** : `ORDER BY passee_le DESC LIMIT 10`, en lisant les feuilles dans l'ordre (ou à l'envers), sans trier les résultats.

## Les façons de lire une table

Le plan d'exécution dit comment PostgreSQL a lu les données. Quatre parcours reviennent tout le temps :

| Parcours | Ce qu'il fait | Quand PostgreSQL le choisit |
|---|---|---|
| `Seq Scan` | lit toute la table, page après page | pas d'index utile, ou une grande partie des lignes demandée |
| `Index Scan` | descend l'index, puis lit chaque ligne trouvée dans la table | peu de lignes, ou un ordre fourni par l'index |
| `Index Only Scan` | répond avec l'index seul, sans lire la table | toutes les colonnes demandées sont dans l'index |
| `Bitmap Heap Scan` | relève d'abord les adresses dans l'index, puis lit les pages de la table dans l'ordre | un nombre moyen de lignes, dispersées dans la table |

Lire une ligne trouvée par l'index coûte une page de table de plus, à un endroit quelconque. Quand une requête demande une grande partie des lignes, ces lectures dispersées coûtent plus cher que de tout lire d'un trait : PostgreSQL ignore alors l'index, et il a raison (voir la [page I.8.3](../usages/)).

## Lire un plan

`EXPLAIN (ANALYZE, BUFFERS)` exécute la requête et dit ce qu'elle a vraiment fait. L'écran « Mes commandes », avec l'index `(client_id, passee_le)` :

```sql
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, passee_le, montant FROM commande
WHERE client_id = 4242 ORDER BY passee_le DESC LIMIT 10;
```

```text
 Limit (actual rows=10.00 loops=1)
   Buffers: shared hit=13
   ->  Index Scan Backward using commande_client_date on commande (actual rows=10.00 loops=1)
         Index Cond: (client_id = 4242)
         Index Searches: 1
         Buffers: shared hit=13
```

- **`Index Scan Backward`** : l'index est lu à l'envers, du plus récent au plus ancien ; aucun tri n'est nécessaire.
- **`Index Cond`** : la condition résolue par l'index.
- **`Buffers: shared hit=13`** : 13 pages lues, toutes en mémoire (`hit`). Les pages lues sur disque apparaîtraient en `read`. C'est l'indicateur le plus fiable : il ne dépend ni de la machine ni de la charge du moment.
- **`Index Searches: 1`** : le nombre de descentes dans l'arbre, affiché depuis PostgreSQL 18.

Les 13 pages se décomposent ainsi : 3 pages d'index pour descendre de la racine jusqu'à la feuille, puis une page de table par commande trouvée, soit 10. Sans index, la même requête lit les 22 728 pages de la table.

La [page suivante](../composite/) montre pourquoi le même index, avec ses colonnes dans l'autre ordre, en lit 4 267.
