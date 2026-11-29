---
title: "A.3 Une base, plusieurs usages"
weight: 3
aliases:
  - /docs/postgresql/polyvalence/
---

# A.3 Une base, plusieurs usages

Une application ne se contente pas de tables. Il faut chercher des produits par mots-clés, envoyer des e-mails en arrière-plan, empêcher deux livraisons au même moment, parfois calculer des distances ou trouver des produits similaires. Chacun de ces besoins a son outil spécialisé. PostgreSQL les couvre presque tous, nativement ou par une extension.

![PostgreSQL au centre de huit usages : relationnel, document, plein texte et file de tâches fournis avec la base ; géospatial, vecteurs et tâches planifiées par extension ; séries temporelles dans les deux cas](usages.svg)

L'avantage n'est pas seulement d'avoir un outil de moins. **Tout ce qui est dans PostgreSQL partage ses transactions.** Une commande et la tâche qui enverra son e-mail de confirmation sont validées ensemble, ou pas du tout. Avec une file de messages séparée, il faut un mécanisme de plus pour garantir cela : c'est le pattern outbox du [chapitre II.2](../../../echanges/outbox/).

Les usages natifs ci-dessous sont démontrés par [`demo.sh`](demo.sh) et [`demo.sql`](demo.sql) sur PostgreSQL 18. La sortie complète est dans [`resultats.txt`](resultats.txt).

## Recherche plein texte

PostgreSQL découpe un texte en mots, les ramène à leur racine selon la langue (*moulins* → *moulin*), les indexe, et classe les résultats par pertinence. Avec l'extension `unaccent`, fournie avec la base, les accents ne gênent plus.

```sql
-- Configuration française qui ignore les accents
CREATE TEXT SEARCH CONFIGURATION fr (COPY = french);
ALTER TEXT SEARCH CONFIGURATION fr
  ALTER MAPPING FOR hword, hword_part, word WITH unaccent, french_stem;

-- Colonne de recherche tenue à jour par la base, le libellé pèse plus que la description
ALTER TABLE produit ADD COLUMN recherche tsvector GENERATED ALWAYS AS (
  setweight(to_tsvector('fr', libelle), 'A') || setweight(to_tsvector('fr', description), 'B')
) STORED;
CREATE INDEX produit_recherche_gin ON produit USING gin (recherche);
```

```text
SELECT libelle FROM produit, websearch_to_tsquery('fr', 'moulins ceramique') q
WHERE recherche @@ q;
  Moulin à café manuel                      ← pluriel et accent retrouvés

… websearch_to_tsquery('fr', 'cafetiere OR moulin -electrique')
  Moulin à café manuel
  Cafetière à piston                        ← le moulin électrique est exclu
```

`websearch_to_tsquery` comprend la syntaxe d'un moteur de recherche : guillemets, `OR`, exclusion par `-`. L'extension `pg_trgm`, également fournie, ajoute la tolérance aux fautes de frappe par similarité de trigrammes.

## File de tâches

Une file de tâches se construit avec une table et une clause : `FOR UPDATE SKIP LOCKED`. Chaque worker verrouille les tâches qu'il prend, et saute celles qu'un autre tient déjà.

```sql
-- Chaque worker, dans sa transaction
SELECT id, charge FROM tache
WHERE pris_par IS NULL
ORDER BY id
LIMIT 3
FOR UPDATE SKIP LOCKED;
```

```text
 worker | id
--------+----
 w1     |  1
 w1     |  2
 w1     |  3
 w2     |  4      ← w2 n'attend pas w1 et ne reprend aucune de ses tâches
 w2     |  5
 w2     |  6
```

Si un worker tombe, sa transaction s'annule et ses tâches redeviennent disponibles. `LISTEN` et `NOTIFY` permettent de réveiller les workers dès qu'une tâche arrive, sans interroger la table en boucle. L'extension `pgmq` fournit une file complète sur ce principe.

## Contraintes d'exclusion

Le [chapitre I.3](../../../donnees/transactions/isolation/) a montré qu'une contrainte est le meilleur remède à une anomalie de concurrence. PostgreSQL va au-delà de `UNIQUE` : une **contrainte d'exclusion** interdit que deux lignes se « chevauchent » selon un opérateur. Deux créneaux de livraison du même livreur ne peuvent pas se superposer :

```sql
CREATE EXTENSION btree_gist;   -- fournie avec PostgreSQL

CREATE TABLE creneau_livraison (
  livreur_id int       NOT NULL,
  commande   text      NOT NULL,
  periode    tstzrange NOT NULL,
  EXCLUDE USING gist (livreur_id WITH =, periode WITH &&)
);

INSERT INTO creneau_livraison VALUES
  (1, 'c42', '[2026-12-01 09:00+01, 2026-12-01 10:00+01)'),
  (1, 'c43', '[2026-12-01 10:00+01, 2026-12-01 11:00+01)');   -- accolé : accepté

INSERT INTO creneau_livraison VALUES
  (1, 'c44', '[2026-12-01 10:30+01, 2026-12-01 11:30+01)');
-- ERROR:  conflicting key value violates exclusion constraint
```

La règle tient à tous les niveaux d'isolation, contre toutes les applications, sans `SELECT` préalable ni verrou explicite.

## Avec une extension

Les usages suivants demandent une extension open source. Elles s'installent avec `CREATE EXTENSION` et sont proposées par la plupart des offres gérées.

- **Géospatial : PostGIS.** Points, lignes, polygones, projections, calculs de distance et d'inclusion, index spatiaux. C'est la référence du domaine, base ou non : « les points relais à moins de 5 km de l'adresse de livraison ».
- **Vecteurs : pgvector.** Stocke des vecteurs (les *embeddings* produits par un modèle d'apprentissage) et cherche les plus proches, avec des index HNSW ou IVFFlat. Il sert la recherche par similarité (« produits semblables ») et la recherche augmentée des applications d'IA, sans base vectorielle séparée.
- **Séries temporelles.** Le partitionnement natif par date et les index BRIN, minuscules sur les données rangées dans l'ordre chronologique, suffisent souvent. L'extension TimescaleDB ajoute la compression et les agrégats continus.
- **Tâches planifiées : pg_cron.** Lance des requêtes selon une syntaxe cron, dans la base : purger les paniers abandonnés chaque nuit, rafraîchir une vue matérialisée chaque heure.

## Ce que PostgreSQL remplace souvent

| Besoin | Outil spécialisé courant | Dans PostgreSQL |
|---|---|---|
| Documents JSON | MongoDB | `jsonb`, index GIN, SQL/JSON |
| Recherche de produits | Elasticsearch, OpenSearch | `tsvector`, `pg_trgm` |
| File de tâches | RabbitMQ, Redis | `SKIP LOCKED`, `LISTEN`/`NOTIFY`, `pgmq` |
| Géographie | — | PostGIS |
| Recherche par similarité | Pinecone, Qdrant, Weaviate | pgvector |
| Métriques horodatées | InfluxDB | Partitions, BRIN, TimescaleDB |
| Planificateur | cron sur un serveur | pg_cron |

« Souvent » ne veut pas dire « toujours » : chaque outil spécialisé reste meilleur sur son terrain au-delà d'un certain volume ou d'un certain niveau d'exigence. La [page suivante](../limites/) dit où se trouvent ces seuils.
