-- Démonstration : ce que PostgreSQL 18 fait sans autre outil.
-- Lancé par demo.sh. Chaque section affiche une requête et son résultat.
\set ON_ERROR_STOP on
SET client_min_messages = warning;
SET timezone = 'Europe/Paris';
\pset footer off

CREATE EXTENSION IF NOT EXISTS unaccent;
CREATE EXTENSION IF NOT EXISTS btree_gist;
CREATE EXTENSION IF NOT EXISTS dblink;

-- ===================================================================
\echo '=== 1. Document : caractéristiques variables en jsonb, index GIN ==='
-- ===================================================================
CREATE TABLE produit (
  id               bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  libelle          text   NOT NULL,
  description      text   NOT NULL,
  prix             numeric(10,2) NOT NULL,
  caracteristiques jsonb  NOT NULL DEFAULT '{}'
    CHECK (jsonb_typeof(caracteristiques) = 'object')
);

INSERT INTO produit (libelle, description, prix, caracteristiques) VALUES
  ('Moulin à café manuel', 'Moulin à meules coniques en céramique, réglage fin de la mouture.', 39.90,
   '{"meule": "céramique", "electrique": false, "capacite_g": 30}'),
  ('Moulin à café électrique', 'Moulin électrique à meules plates en acier, 15 réglages.', 129.00,
   '{"meule": "acier", "electrique": true, "puissance_w": 150, "reglages": 15}'),
  ('Filtres papier n°4', 'Boîte de 100 filtres papier non blanchis.', 4.50,
   '{"taille": "4", "quantite": 100, "blanchi": false}'),
  ('Cafetière à piston', 'Cafetière à piston en verre borosilicaté, un litre.', 29.00,
   '{"contenance_l": 1.0, "matiere": "verre"}');

-- 200 000 produits de remplissage, pour que l'index soit réellement utilisé
INSERT INTO produit (libelle, description, prix, caracteristiques)
SELECT 'Article ' || g, 'Accessoire divers numéro ' || g, (g % 500) + 0.99,
       jsonb_build_object('lot', g % 1000, 'electrique', g % 7 = 0)
FROM generate_series(1, 200000) g;

CREATE INDEX produit_caracteristiques_gin ON produit USING gin (caracteristiques jsonb_path_ops);
ANALYZE produit;

\echo '--- Les moulins à meule céramique (opérateur de contenance @>)'
SELECT id, libelle, caracteristiques->>'capacite_g' AS capacite_g
FROM produit
WHERE caracteristiques @> '{"meule": "céramique"}';

\echo '--- Le plan utilise l''index GIN'
EXPLAIN (COSTS OFF)
SELECT id FROM produit WHERE caracteristiques @> '{"meule": "céramique"}';

\echo '--- Chemin SQL/JSON : produits électriques de plus de 100 W'
SELECT libelle, caracteristiques->'puissance_w' AS puissance_w
FROM produit
WHERE caracteristiques @@ '$.puissance_w > 100';

-- ===================================================================
\echo '=== 2. Document imbriqué : une commande en jsonb, dépliée par JSON_TABLE ==='
-- ===================================================================
CREATE TABLE commande_doc (id text PRIMARY KEY, doc jsonb NOT NULL);
INSERT INTO commande_doc VALUES ('c42', '{
  "client": "u7",
  "adresseLivraison": {"ville": "Lyon", "codePostal": "69003"},
  "lignes": [
    {"numero": 1, "produitId": 1, "libelle": "Moulin à café manuel", "prixUnitaire": 39.90, "quantite": 1},
    {"numero": 2, "produitId": 3, "libelle": "Filtres papier n°4",  "prixUnitaire": 4.50,  "quantite": 2}
  ]}');

SELECT c.id, l.*
FROM commande_doc c,
     JSON_TABLE(c.doc, '$.lignes[*]' COLUMNS (
       numero        int           PATH '$.numero',
       libelle       text          PATH '$.libelle',
       prix_unitaire numeric(10,2) PATH '$.prixUnitaire',
       quantite      int           PATH '$.quantite'
     )) AS l;

-- Le prix du moulin a augmenté depuis la commande
UPDATE produit SET prix = 42.00 WHERE id = 1;

\echo '--- Jointure entre le document et la table relationnelle'
SELECT l.libelle AS dans_la_commande, l.prix_unitaire AS prix_paye, p.prix AS prix_actuel
FROM commande_doc c,
     JSON_TABLE(c.doc, '$.lignes[*]' COLUMNS (produit_id bigint PATH '$.produitId',
                                               libelle text PATH '$.libelle',
                                               prix_unitaire numeric(10,2) PATH '$.prixUnitaire')) AS l
JOIN produit p ON p.id = l.produit_id;

-- ===================================================================
\echo '=== 3. Recherche plein texte en français ==='
-- ===================================================================
CREATE TEXT SEARCH CONFIGURATION fr (COPY = french);
ALTER TEXT SEARCH CONFIGURATION fr
  ALTER MAPPING FOR hword, hword_part, word WITH unaccent, french_stem;

ALTER TABLE produit ADD COLUMN recherche tsvector
  GENERATED ALWAYS AS (
    setweight(to_tsvector('fr', libelle), 'A') || setweight(to_tsvector('fr', description), 'B')
  ) STORED;
CREATE INDEX produit_recherche_gin ON produit USING gin (recherche);
ANALYZE produit;

\echo '--- « moulins ceramique » : pluriel et accent ne gênent pas'
SELECT libelle, round(ts_rank(recherche, q)::numeric, 3) AS pertinence
FROM produit, websearch_to_tsquery('fr', 'moulins ceramique') q
WHERE recherche @@ q
ORDER BY pertinence DESC;

\echo '--- « cafetiere OR moulin -electrique » : syntaxe de moteur de recherche'
SELECT libelle
FROM produit, websearch_to_tsquery('fr', 'cafetiere OR moulin -electrique') q
WHERE recherche @@ q;

-- ===================================================================
\echo '=== 4. File de tâches : deux workers, aucune tâche prise deux fois ==='
-- ===================================================================
CREATE TABLE tache (
  id        bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  type      text NOT NULL,
  charge    jsonb NOT NULL,
  cree_le   timestamptz NOT NULL DEFAULT now(),
  pris_par  text
);
INSERT INTO tache (type, charge)
SELECT 'envoyer_email', jsonb_build_object('commande', 'c' || g) FROM generate_series(1, 6) g;

\o /dev/null
SELECT dblink_connect('w1', 'dbname=postgres user=postgres');
SELECT dblink_connect('w2', 'dbname=postgres user=postgres');
SELECT dblink_exec('w1', 'BEGIN');
SELECT dblink_exec('w2', 'BEGIN');
\o

-- Chaque worker prend 3 tâches ; SKIP LOCKED saute celles qu'un autre tient déjà
SELECT 'w1' AS worker, id FROM dblink('w1', $$
  SELECT id FROM tache WHERE pris_par IS NULL ORDER BY id LIMIT 3 FOR UPDATE SKIP LOCKED
$$) AS t(id bigint)
UNION ALL
SELECT 'w2', id FROM dblink('w2', $$
  SELECT id FROM tache WHERE pris_par IS NULL ORDER BY id LIMIT 3 FOR UPDATE SKIP LOCKED
$$) AS t(id bigint);

\o /dev/null
SELECT dblink_exec('w1', 'ROLLBACK');
SELECT dblink_exec('w2', 'ROLLBACK');
SELECT dblink_disconnect('w1');
SELECT dblink_disconnect('w2');
\o

-- ===================================================================
\echo '=== 5. Contrainte d''exclusion : deux créneaux d''un livreur ne se chevauchent pas ==='
-- ===================================================================
CREATE TABLE creneau_livraison (
  livreur_id int       NOT NULL,
  commande   text      NOT NULL,
  periode    tstzrange NOT NULL,
  EXCLUDE USING gist (livreur_id WITH =, periode WITH &&)
);
INSERT INTO creneau_livraison VALUES
  (1, 'c42', '[2026-12-01 09:00+01, 2026-12-01 10:00+01)'),
  (1, 'c43', '[2026-12-01 10:00+01, 2026-12-01 11:00+01)');   -- accolé : accepté

\echo '--- Un créneau qui chevauche est refusé par la base'
\set ON_ERROR_STOP off
INSERT INTO creneau_livraison VALUES
  (1, 'c44', '[2026-12-01 10:30+01, 2026-12-01 11:30+01)');
\set ON_ERROR_STOP on

SELECT livreur_id, commande, periode FROM creneau_livraison ORDER BY periode;
