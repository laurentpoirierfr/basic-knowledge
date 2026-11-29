---
title: "I.9.1 Versionner le schéma"
weight: 1
---

# I.9.1 Versionner le schéma

## Le schéma est du code

Modifier le schéma à la main, dans un client SQL, sur chaque environnement, c'est garantir que la recette et la production divergent. Le schéma se **versionne** comme le code : une suite de **migrations** numérotées, chacune une petite étape, appliquées dans l'ordre, une seule fois, sur chaque base. L'état d'une base se résume alors à un numéro : la dernière migration appliquée.

## golang-migrate

[golang-migrate](https://github.com/golang-migrate/migrate) est l'outil le plus répandu en Go. Chaque migration est une paire de fichiers SQL : `up` pour l'appliquer, `down` pour la défaire.

```text
migrations/
├── 0001_creer_commande.up.sql
├── 0001_creer_commande.down.sql
├── 0002_index_client.up.sql
├── 0002_index_client.down.sql
├── …
├── 0007_supprimer_montant.up.sql
└── 0007_supprimer_montant.down.sql
```

![Les fichiers de migration numérotés sont embarqués dans le binaire Go par go:embed ; golang-migrate les applique à PostgreSQL et note la version atteinte dans schema_migrations](migrate.svg)

Les fichiers restent du SQL ordinaire, lisible et relu comme tel. Ils sont **embarqués** dans le binaire par `//go:embed`, et golang-migrate les lit par sa source `iofs` :

```go
//go:embed migrations/*.sql
var fichiers embed.FS

source, err := iofs.New(fichiers, "migrations")
m, err := migrate.NewWithSourceInstance("iofs", source, "pgx5://"+strings.TrimPrefix(url, "postgres://"))
err = m.Up()       // appliquer tout ce qui manque
err = m.Migrate(5) // aller à la version 5, en montant ou en descendant
```

Le binaire déployé connaît exactement le schéma qu'il attend : pas de dossier à copier à côté, pas de décalage possible entre le code et ses migrations. On les applique au démarrage, ou par une commande dédiée lancée avant le déploiement. golang-migrate pose un verrou consultatif (*advisory lock*) pendant qu'il travaille : deux instances qui démarrent en même temps n'appliquent pas deux fois la même migration.

## La table `schema_migrations`

golang-migrate note la version atteinte dans une table à une seule ligne, `schema_migrations`, avec deux colonnes : `version` et `dirty`. Avant d'appliquer une migration, il écrit son numéro avec `dirty = true` ; après succès, il repasse `dirty` à `false`. Si la migration échoue, la base reste marquée **dirty**, et golang-migrate refuse d'aller plus loin :

```text
version du schéma : 5, dirty
relancer la migration : Dirty database version 5. Fix and force version.
```

C'est une sécurité : l'outil ne sait pas ce qui a été fait ou non, et laisse un humain décider. Pour en sortir, on regarde l'état réel du schéma, puis on **force** la version qui lui correspond :

```text
la transaction longue est terminée ; la migration 5 a échoué en entier, rien n'est resté à moitié fait :
  m.Force(4) : version du schéma 4
  m.Migrate(5) : version du schéma 5
```

Ici, la migration 5 a échoué en entier : PostgreSQL exécute un fichier de plusieurs instructions dans une seule transaction implicite, et l'a annulé. Le schéma est donc à la version 4, qu'on force, avant de relancer. Une migration qui fait des choses hors transaction (un `CREATE INDEX CONCURRENTLY` interrompu laisse un index invalide) demande de nettoyer avant de forcer.

## Quelques règles

- **Une migration publiée ne se modifie plus.** Elle a peut-être déjà été appliquée quelque part ; on corrige par une nouvelle migration.
- **Une migration, une intention**, et de préférence une seule instruction risquée. Les deux étapes d'une contrainte ([page suivante](../verrous/)) sont deux migrations.
- **Le `down` est utile en développement**, rarement en production : défaire une suppression de colonne ne fait pas revenir les données. Le `down` de la migration 7 recrée `montant` et le recalcule depuis `total_centimes`, ce qui n'est possible que parce que l'information n'a pas été perdue.
- **Les données de référence** (statuts, pays) peuvent vivre dans des migrations ; les données de test, non.

La [page suivante](../verrous/) montre ce qu'une migration fait subir à la base pendant qu'elle s'exécute.
