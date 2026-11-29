---
title: "I.8.3 Couvrant, partiel, d'expression"
weight: 3
---

# I.8.3 Couvrant, partiel, d'expression, et ce qu'un index coûte

## L'index couvrant

Un `Index Scan` lit la table pour chaque ligne trouvée. Si l'index contient **toutes les colonnes demandées**, PostgreSQL peut s'en passer : c'est l'`Index Only Scan`. On ajoute à l'index les colonnes seulement lues, avec `INCLUDE` : elles sont stockées dans les feuilles, sans participer au tri.

```sql
CREATE INDEX commande_client_date_incl ON commande (client_id, passee_le) INCLUDE (montant);

SELECT passee_le, montant FROM commande
WHERE client_id = 4242 ORDER BY passee_le DESC LIMIT 10;
```

| Index | Plan | Pages lues |
|---|---|---|
| `(client_id, passee_le)` | `Index Scan` | 13 |
| `(client_id, passee_le) INCLUDE (montant)` | `Index Only Scan` | 4 |

L'`Index Only Scan` a une condition : PostgreSQL doit savoir que les pages de la table ne contiennent que des lignes visibles par tous, ce que tient à jour la **carte de visibilité** lors d'un `VACUUM`. Sur une table très modifiée, il retourne lire la table pour les pages récemment écrites. C'est pourquoi le banc d'essai lance un `VACUUM` avant la mesure.

## L'index partiel

La file du back-office ne s'intéresse qu'aux commandes **en attente**, 1 % de la table. Un index complet sur `statut` en indexe 100 %. Un **index partiel** n'indexe que les lignes qui vérifient une condition :

```sql
CREATE INDEX commande_en_attente ON commande (passee_le) WHERE statut = 'EN_ATTENTE';

SELECT id, passee_le FROM commande
WHERE statut = 'EN_ATTENTE' ORDER BY passee_le LIMIT 20;
```

| Index | Taille | Plan | Pages lues |
|---|---|---|---|
| aucun | | `Seq Scan` | 22 728 |
| `(statut)` | 13 Mo | `Index Scan` | 13 295 |
| `(passee_le) WHERE statut = 'EN_ATTENTE'` | 456 Ko | `Index Scan` | 22 |

L'index sur `statut` trouve les 20 000 commandes en attente, mais elles sont dispersées dans la table et non triées par date : PostgreSQL les lit toutes. L'index partiel est 30 fois plus petit, contient déjà les commandes en attente triées par date, et ne lit que les 20 premières. C'est aussi ce que fait l'index `UNIQUE … WHERE supprime IS NULL` du [chapitre I.6](../../historisation/supprimer/).

## L'index d'expression

Un index sur `email` ne sert pas à une requête sur `lower(email)` : l'index contient les e-mails tels qu'ils ont été saisis, pas leur forme en minuscules. On indexe l'expression elle-même :

```sql
CREATE INDEX commande_email_lower ON commande (lower(email));
```

| Requête `WHERE lower(email) = 'client4242@exemple.fr'` | Plan | Pages lues | Durée |
|---|---|---|---|
| avec un index sur `email` | `Seq Scan` | 22 728 | 671 ms |
| avec un index sur `lower(email)` | `Bitmap Heap Scan` | 4 | 0,01 ms |

La requête doit écrire **exactement** la même expression que l'index. C'est le même mécanisme que l'index du jour métier `((passee_le AT TIME ZONE 'Europe/Paris')::date)` du [chapitre I.7](../../temps-argent/fuseaux/).

## Pourquoi un index n'est pas utilisé

Un index existe, et pourtant le plan affiche `Seq Scan`. Les causes les plus fréquentes :

- **Une fonction appliquée à la colonne.** `WHERE passee_le::date = '2026-11-28'` transforme chaque valeur avant de la comparer : l'index sur `passee_le` ne sert plus. On réécrit la condition en intervalle sur la colonne brute, ou on indexe l'expression.

  | Requête | Plan | Pages lues | Durée |
  |---|---|---|---|
  | `WHERE passee_le::date = date '2026-11-28'` | `Seq Scan` | 22 728 | 258 ms |
  | `WHERE passee_le >= '2026-11-28' AND passee_le < '2026-11-29'` | `Index Only Scan` | 11 | 0,29 ms |

- **Trop de lignes demandées.** Pour additionner le montant des commandes livrées (90 % de la table), lire toute la table d'un trait coûte moins cher que 1,8 million d'allers-retours entre l'index et la table. Le plan choisit `Seq Scan` malgré l'index sur `statut`, **et il a raison** : un index ne sert qu'à une requête sélective.
- **Des types différents.** Comparer une colonne `bigint` à un paramètre `numeric`, ou un `text` à un `varchar` avec une autre collation, peut forcer une conversion de la colonne.
- **Un `LIKE` qui commence par `%`.** `email LIKE '%@exemple.fr'` ne peut pas utiliser le tri : on ne sait pas par où commencer. L'extension `pg_trgm` propose des index adaptés ([annexe A](../../../annexes/postgresql/polyvalence/)).
- **Des statistiques périmées.** Après un chargement massif, l'optimiseur ignore la nouvelle distribution des données jusqu'au prochain `ANALYZE`, que l'*autovacuum* lance tôt ou tard.

## Ce qu'un index coûte

Un index n'est pas gratuit : il occupe de la place, et **chaque écriture dans la table met à jour tous ses index**.

| Index du banc d'essai | Taille |
|---|---|
| `lower(email)` | 86 Mo |
| `email` | 86 Mo |
| `(client_id, passee_le) INCLUDE (montant)` | 77 Mo |
| `passee_le` | 43 Mo |
| clé primaire `id` | 43 Mo |
| `statut` | 13 Mo |
| `passee_le WHERE statut = 'EN_ATTENTE'` | 456 Ko |

La table elle-même fait 178 Mo : les sept index en occupent plus du double. À l'écriture :

| Index sur la table | Insertion de 100 000 commandes |
|---|---|
| 1 (la clé primaire) | 270 ms |
| 7 | 2 211 ms |

Sur trois passages, l'insertion avec sept index est 8 à 9 fois plus lente. Les durées varient d'un passage à l'autre ; le rapport, lui, reste.

Un index que personne n'utilise ne coûte donc que des écritures. PostgreSQL compte les utilisations de chaque index :

```sql
SELECT indexrelname, idx_scan, pg_size_pretty(pg_relation_size(indexrelid)) AS taille
FROM pg_stat_user_indexes
WHERE idx_scan = 0
ORDER BY pg_relation_size(indexrelid) DESC;
```

Un index à `idx_scan = 0` depuis des semaines, hors clé primaire et contrainte `UNIQUE`, est un candidat à la suppression.

## Le banc d'essai

Le script [`bench.sh`](bench.sh) lance PostgreSQL 18 dans un conteneur et exécute [`bench.sql`](bench.sql), en une quarantaine de secondes. Chaque requête est exécutée cinq fois, et la meilleure durée est retenue : les données sont en mémoire. Les nombres de pages ne dépendent pas de la machine ; les durées, si. Sortie complète : [`resultats.txt`](resultats.txt).

## Ce qu'il faut retenir du chapitre

- **Un index est une copie triée qui pointe vers la table** : il sert l'égalité, l'intervalle et le tri, en quelques pages quelle que soit la taille de la table.
- **L'ordre des colonnes d'un index composite décide de tout** : l'égalité d'abord, l'intervalle ou le tri ensuite.
- **Les index spécialisés lisent moins** : couvrant pour éviter la table, partiel pour n'indexer que ce qu'on cherche, d'expression pour une colonne transformée.
- **Un index ignoré a souvent une bonne raison** : une fonction sur la colonne, une requête peu sélective, des statistiques périmées. `EXPLAIN (ANALYZE, BUFFERS)` le dit.
- **Chaque index se paie à chaque écriture** : on crée ceux dont une requête réelle a besoin, et on supprime ceux qui ne servent pas.
