---
title: "I.9.2 Les verrous d'une migration"
weight: 2
---

# I.9.2 Les verrous d'une migration

Presque toute instruction qui change le schéma prend un **verrou** sur la table. La question n'est pas de l'éviter, mais de savoir lequel, et combien de temps il est tenu.

## Les verrous de table

PostgreSQL a huit niveaux de verrous de table. Trois suffisent pour raisonner :

| Verrou | Pris par | Bloque |
|---|---|---|
| `ACCESS SHARE` | toute lecture (`SELECT`) | seulement `ACCESS EXCLUSIVE` |
| `SHARE UPDATE EXCLUSIVE` | `CREATE INDEX CONCURRENTLY`, `VALIDATE CONSTRAINT`, `VACUUM` | les autres opérations de schéma, mais ni les lectures ni les écritures |
| `ACCESS EXCLUSIVE` | la plupart des `ALTER TABLE`, `DROP` | **tout**, lectures comprises |

`CREATE INDEX` ordinaire prend un verrou `SHARE` : les lectures passent, les **écritures** attendent jusqu'à la fin de la construction.

## Un index sans bloquer les écritures

La démonstration construit un index sur le client d'un million de commandes, pendant que l'application insère une commande toutes les 5 ms :

```text
=== 1. Appliquer les migrations 1 à 4, pendant que l'application écrit
version du schéma avant : aucune
0001_creer_commande          : 2.8 s (un million de lignes)
CREATE INDEX ordinaire       : 1.9 s ; plus longue attente d'une écriture : 1.9 s
0002_index_client            : 2.3 s ; plus longue attente d'une écriture : moins de 0,1 s
0003_montant_positif         : moins de 0,1 s (NOT VALID : aucune ligne relue)
0004_valider_montant_positif : 0.1 s (le million de lignes relu, écritures permises)
version du schéma après : 4
```

L'index ordinaire bloque les commandes pendant toute sa construction. `CREATE INDEX CONCURRENTLY` construit l'index en plusieurs passes, un peu plus lentement, sans les bloquer. Deux contraintes :

- il **ne peut pas** s'exécuter dans une transaction : la migration 0002 ne contient donc que cette instruction ;
- s'il échoue, il laisse un index marqué invalide, à supprimer (`DROP INDEX CONCURRENTLY`) avant de recommencer.

## Une contrainte en deux temps

Ajouter une contrainte `CHECK` ou une clé étrangère relit toute la table pour vérifier les lignes existantes, sous verrou `ACCESS EXCLUSIVE`. On la coupe en deux migrations :

```sql
-- 0003 : la contrainte s'applique aux nouvelles lignes, sans relire les anciennes.
ALTER TABLE commande ADD CONSTRAINT commande_montant_check CHECK (montant >= 0) NOT VALID;

-- 0004 : relire les lignes existantes, sous un verrou qui laisse passer lectures et écritures.
ALTER TABLE commande VALIDATE CONSTRAINT commande_montant_check;
```

Dans un seul fichier, les deux partageraient la même transaction, et le verrou exclusif du premier serait tenu pendant toute la validation : le découpage ne servirait à rien. Le même principe vaut pour `NOT NULL` sur une colonne existante : une contrainte `CHECK (col IS NOT NULL) NOT VALID`, sa validation, puis `SET NOT NULL`, que PostgreSQL accepte alors sans relire la table.

## La file d'attente des verrous

Ajouter une colonne facultative sans valeur par défaut est instantané : PostgreSQL ne touche qu'au catalogue. Mais il lui faut, un instant, le verrou `ACCESS EXCLUSIVE`. Et si une transaction tient déjà un verrou de lecture sur la table (un rapport, une requête d'analyse, une session restée ouverte), l'`ALTER` attend. Le piège est ailleurs : PostgreSQL sert les verrous **dans l'ordre d'arrivée**, et toutes les requêtes qui arrivent après l'`ALTER` attendent **derrière lui**, même celles qui ne gênent pas la lecture en cours.

![La file d'attente des verrous : un rapport tient un verrou de lecture, l'ALTER TABLE attend le verrou exclusif, et une simple insertion attend derrière l'ALTER](file-attente.svg)

```text
=== 2. Les verrous : la file d'attente, lock_timeout, et l'état dirty
une transaction de lecture reste ouverte 1,5 s sur la table commande
ALTER TABLE sans lock_timeout : une simple insertion attend 1.4 s derrière lui
```

Une migration « instantanée » vient de bloquer toutes les commandes pendant 1,4 s. Avec un rapport de dix minutes, ce serait dix minutes.

## `lock_timeout` : renoncer plutôt que bloquer

Le remède est de ne jamais attendre un verrou longtemps. La migration 0005 commence par fixer un délai :

```sql
SET lock_timeout = '100ms';
ALTER TABLE commande ADD COLUMN total_centimes int;
```

```text
0005 avec lock_timeout = 100 ms : échec, 55P03 canceling statement due to lock timeout ; l'insertion a attendu moins de 0,1 s
version du schéma : 5, dirty
```

La migration échoue au lieu de bloquer, l'application n'a pas attendu plus de 100 ms, et le schéma est marqué `dirty` ([page précédente](../versionner/)). On réessaie un peu plus tard, quand la transaction longue est finie, ou automatiquement, quelques fois, avec une attente entre les essais ([chapitre III.8](../../../architecture/resilience/reessayer/)). Un `statement_timeout` sur les sessions de rapport, et une alerte sur les transactions ouvertes depuis longtemps (`pg_stat_activity`), réduisent les occasions.

## Ce qui est rapide, et ce qui réécrit la table

| Opération | Dans PostgreSQL 18 |
|---|---|
| `ADD COLUMN` facultative, ou avec une valeur par défaut constante | instantané (catalogue seul) |
| `ADD COLUMN … DEFAULT gen_random_uuid()`, ou toute autre valeur volatile | réécrit toute la table (`now()`, elle, est stable : instantané) |
| `ALTER COLUMN … TYPE` vers un type incompatible (`numeric` vers `int`) | réécrit toute la table, sous verrou exclusif |
| `DROP COLUMN` | instantané : la colonne est masquée, l'espace récupéré plus tard |
| `RENAME COLUMN` | instantané, mais casse immédiatement le code qui utilise l'ancien nom |
| `CREATE INDEX` | bloque les écritures : utiliser `CONCURRENTLY` |
| `ADD CONSTRAINT` (`CHECK`, clé étrangère) | relit la table : `NOT VALID`, puis `VALIDATE` |

Les deux lignes qui réécrivent ou cassent (changer un type, renommer) sont justement celles du fil rouge. Elles ne se font pas en une migration : c'est l'objet de la [page suivante](../etendre-contracter/).
