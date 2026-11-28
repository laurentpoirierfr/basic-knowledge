---
title: "A.1 Pourquoi PostgreSQL"
weight: 1
aliases:
  - /docs/postgresql/pourquoi/
---

# A.1 Pourquoi PostgreSQL

## Quarante ans de recherche et de production

PostgreSQL descend de POSTGRES, un projet de recherche lancé en 1986 à l'université de Berkeley par Michael Stonebraker. Le langage SQL y est ajouté en 1995, et le projet prend le nom de PostgreSQL en 1996. Depuis, une version majeure sort chaque année, et chacune est maintenue cinq ans. Ce livre utilise PostgreSQL 18, sorti en septembre 2025.

Cette longévité a une conséquence pratique : les comportements de PostgreSQL sont documentés, discutés et éprouvés. Quand la démonstration du [chapitre I.3](../../../donnees/transactions/isolation/) montre ce que garantit `REPEATABLE READ`, elle décrit un comportement stable depuis des années.

## Une licence libre, sans propriétaire

PostgreSQL est distribué sous la **licence PostgreSQL**, proche des licences BSD et MIT : on peut l'utiliser, le modifier et le redistribuer, y compris dans un produit commercial, sans rien reverser.

Surtout, **aucune entreprise ne possède PostgreSQL**. Le projet est porté par une communauté, le *PostgreSQL Global Development Group*, et ses contributeurs travaillent pour des dizaines d'employeurs différents. Personne ne peut donc changer la licence, réserver des fonctions à une édition payante ou abandonner le projet. Pour une équipe qui construit sur le long terme, c'est une garantie que peu de bases offrent : plusieurs bases populaires détenues par une seule société ont changé de licence ces dernières années.

## La rigueur avant la facilité

PostgreSQL a longtemps eu la réputation d'être plus strict que ses concurrents. C'est devenu un atout.

- **Il suit le standard SQL** de près : `JSON_TABLE`, les fonctions de fenêtrage, les expressions de table communes récursives, `MERGE`.
- **Il refuse les données invalides** au lieu de les corriger en silence. Une date `2026-02-30` est une erreur, pas un 2 mars.
- **Ses transactions couvrent aussi le schéma.** Une migration qui crée une table, ajoute une colonne et remplit des données peut échouer à mi-chemin sans rien laisser derrière elle :

```sql
BEGIN;
ALTER TABLE produit ADD COLUMN ean text;
CREATE UNIQUE INDEX produit_ean_uq ON produit (ean);
UPDATE produit SET ean = …;   -- échoue sur un doublon
COMMIT;                       -- rien n'a changé : la colonne et l'index sont annulés
```

Beaucoup de bases valident chaque instruction de schéma aussitôt. Une migration ratée y laisse une base à moitié modifiée.

## Extensible par conception

Dès l'origine, POSTGRES a été pensé pour qu'on lui ajoute des types de données, des fonctions, des opérateurs et des méthodes d'index. C'est ce qui lui permet aujourd'hui de couvrir autant d'usages : PostGIS ajoute la géographie, pgvector les vecteurs, et ces extensions profitent des mêmes transactions, des mêmes sauvegardes et du même SQL que le reste. La [page A.3](../polyvalence/) en fait le tour.

## Partout, et chez tous les fournisseurs

PostgreSQL tourne sur un portable, dans un conteneur, sur un serveur ou dans le cloud. Les grands fournisseurs en proposent tous une version gérée (Amazon RDS et Aurora, Google Cloud SQL et AlloyDB, Azure Database for PostgreSQL), et des services plus récents comme Supabase ou Neon sont construits autour de lui. Une application écrite pour PostgreSQL peut changer d'hébergeur sans changer de base.

Il est aussi devenu la base la plus utilisée par les développeurs professionnels dans l'enquête annuelle de Stack Overflow, devant MySQL, depuis 2023. Recruter, se former ou trouver une réponse est donc facile.

## Ce que cela change pour l'équipe

- **Un choix par défaut.** Pour un nouveau service, la question n'est plus « quelle base ? » mais « y a-t-il une raison de ne pas prendre PostgreSQL ? ». La [page A.4](../limites/) liste ces raisons.
- **Un seul outil à maîtriser.** Sauvegarde, supervision, montée de version, sécurité : chaque base en plus multiplie ce travail.
- **Un vocabulaire commun.** Les chapitres de ce livre s'appuient sur PostgreSQL pour que chacun puisse rejouer les exemples, et vérifier par lui-même.
