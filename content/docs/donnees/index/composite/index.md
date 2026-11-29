---
title: "I.8.2 L'index composite"
weight: 2
---

# I.8.2 L'index composite et l'ordre des colonnes

Un index **composite** porte sur plusieurs colonnes. Ses entrées sont triées sur la première colonne, puis, à égalité, sur la deuxième, comme un annuaire trié par nom, puis par prénom. Cet ordre décide de ce que l'index sait faire.

## Le même index, dans les deux sens

L'écran « Mes commandes » cherche les 10 dernières commandes d'un client : un filtre d'égalité sur `client_id`, un tri sur `passee_le`.

![Avec l'index (client_id, passee_le), les commandes du client 4242 sont contiguës ; avec (passee_le, client_id), elles sont dispersées dans tout l'index](ordre.svg)

| Index | Plan | Pages lues | Durée |
|---|---|---|---|
| aucun | `Seq Scan` | 22 728 | 82 ms |
| `(client_id)` | `Bitmap Heap Scan`, puis tri | 22 | 0,02 ms |
| `(passee_le, client_id)` | `Index Scan` | 4 267 | 19 ms |
| `(client_id, passee_le)` | `Index Scan Backward` | 13 | 0,01 ms |

- **`(client_id)` seul** trouve les 20 commandes du client, les lit toutes, puis les trie pour garder les 10 dernières. C'est déjà bien.
- **`(passee_le, client_id)`** contient les deux colonnes, mais dans le mauvais ordre. Les commandes du client sont dispersées dans tout l'index : PostgreSQL le parcourt depuis la date la plus récente, en vérifiant le client à chaque entrée, jusqu'à en trouver dix. Il lit 4 267 pages : avoir « un index sur les bonnes colonnes » ne suffit pas.
- **`(client_id, passee_le)`** range les commandes du client ensemble, déjà triées par date. PostgreSQL descend à la dernière, lit les dix précédentes, et s'arrête.

## La règle : l'égalité d'abord, l'intervalle ensuite

Dans un index composite, on place :

1. **d'abord les colonnes testées par égalité** (`client_id = …`, `statut = …`) ;
2. **ensuite la colonne de l'intervalle ou du tri** (`passee_le >= …`, `ORDER BY passee_le`).

Après une colonne testée par un intervalle, les colonnes suivantes ne servent plus à guider la recherche : elles ne peuvent être que vérifiées entrée par entrée.

Un index `(a, b)` sert donc :

| Requête | `(a, b)` utile ? |
|---|---|
| `WHERE a = ?` | oui, comme un index sur `a` |
| `WHERE a = ? AND b = ?` | oui |
| `WHERE a = ? AND b > ?` | oui |
| `WHERE a = ? ORDER BY b` | oui, sans tri |
| `WHERE b = ?` | en général non ; parfois, avec le *skip scan* |

Conséquence pratique : un index `(client_id, passee_le)` rend inutile un index `(client_id)` seul. Avant d'ajouter un index, on regarde s'il n'est pas déjà le début d'un autre.

## Le *skip scan* de PostgreSQL 18

Jusqu'à PostgreSQL 17, un index `(statut, passee_le)` ne pouvait servir une requête qui ne filtre que sur `passee_le` qu'en étant parcouru en entier. PostgreSQL 18 sait **sauter** d'une valeur de la première colonne à la suivante : il fait une descente dans l'arbre par statut, puis lit l'intervalle de dates.

```sql
-- Index (statut, passee_le) ; la requête ne filtre pas le statut
SELECT count(*) FROM commande WHERE passee_le >= '2026-11-28 12:00';
```

| Plan | Pages lues | Descentes (`Index Searches`) |
|---|---|---|
| `Index Only Scan` sur `(statut, passee_le)` | 27 | 5 |

Le statut ne prend que 4 valeurs : 5 descentes dans l'arbre suffisent, au lieu d'un parcours complet de l'index. Le *skip scan* ne vaut que si la première colonne a **peu de valeurs distinctes**. Sur une colonne comme `client_id` (100 000 clients), il faudrait 100 000 descentes : PostgreSQL préférera un autre plan. La règle de l'égalité d'abord reste la bonne façon de concevoir un index ; le *skip scan* évite seulement d'en créer un second pour un usage occasionnel.

La [page suivante](../usages/) présente les index spécialisés, et les cas où un index existe mais ne sert pas.
