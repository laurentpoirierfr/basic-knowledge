---
title: "I.9 Migrations sans interruption"
bookCollapseSection: true
weight: 9
---

# Chapitre I.9 — Migrations de schéma sans interruption

Un schéma évolue avec l'application : une colonne s'ajoute, une autre change de type, un index devient nécessaire. Sur une base de développement vide, une migration prend une milliseconde. Sur une table d'un million de lignes, en pleine journée, pendant que l'application écrit, la même migration peut bloquer toutes les commandes. Ce chapitre montre comment **versionner** le schéma avec golang-migrate, ce que **verrouille** une migration, et comment **changer une colonne** sans interrompre le service.

## Le fil rouge : remplacer `montant` par `total_centimes`

La table `commande` stocke son montant en euros, dans une colonne `numeric`. Le [chapitre I.7](../temps-argent/) a montré pourquoi compter en centimes entiers est plus sûr ; l'équipe veut une colonne `total_centimes`. Elle veut aussi un index sur le client et une contrainte de montant positif. La boutique tourne pendant ce temps, et ne doit pas s'arrêter.

La démonstration applique sept migrations, écrites en SQL et embarquées dans un programme Go, sur une table d'un million de lignes :

| Ce que montre la démonstration | Résultat |
|---|---|
| Un index ordinaire, puis `CONCURRENTLY`, pendant que l'application écrit | les écritures bloquées environ 2 s, puis moins de 0,1 s |
| Une contrainte `NOT VALID`, puis validée dans une migration à part | aucune ligne relue sous verrou exclusif |
| Un `ALTER TABLE` derrière une transaction de lecture | une simple insertion attend 1,4 s derrière lui |
| La même migration avec `lock_timeout = 100 ms` | elle échoue vite, l'insertion passe ; le schéma reste `dirty` jusqu'à `Force` |
| Remplacer `montant` par `total_centimes` en quatre versions du schéma | trois versions de l'application, un rattrapage par lots, une instance oubliée |

## Plan du chapitre

1. [Versionner le schéma](versionner/) : golang-migrate, les fichiers `up` et `down` embarqués, `schema_migrations` et l'état `dirty`.
2. [Les verrous d'une migration](verrous/) : la file d'attente, `lock_timeout`, `CONCURRENTLY`, `NOT VALID`.
3. [Étendre puis contracter](etendre-contracter/) : changer une colonne sans casser l'application en service.
