-- Banc d'essai : bigint, UUID v4, UUID v7 et UUID en texte comme clé primaire.
-- PostgreSQL 18 ou plus (fonction uuidv7()).
--
-- Lancé par bench.sh. Mesure, pour chaque type de clé :
--   - le temps d'insertion de :lignes lignes, par lots de 10 000 lignes validés un à un ;
--   - le volume de WAL écrit pendant l'insertion ;
--   - la taille de la table et de l'index de clé primaire, et la densité de ses feuilles.

\set ON_ERROR_STOP on
\if :{?lignes}
\else
  \set lignes 1000000
\endif

CREATE EXTENSION IF NOT EXISTS pgstattuple;

DROP TABLE IF EXISTS k_bigint, k_uuid_v4, k_uuid_v7, k_uuid_texte, resultat;

CREATE TABLE k_bigint     (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, n bigint NOT NULL, libelle text NOT NULL);
CREATE TABLE k_uuid_v4    (id uuid PRIMARY KEY DEFAULT gen_random_uuid(),       n bigint NOT NULL, libelle text NOT NULL);
CREATE TABLE k_uuid_v7    (id uuid PRIMARY KEY DEFAULT uuidv7(),                n bigint NOT NULL, libelle text NOT NULL);
CREATE TABLE k_uuid_texte (id text PRIMARY KEY DEFAULT gen_random_uuid()::text, n bigint NOT NULL, libelle text NOT NULL);

CREATE TABLE resultat (
  cle            text PRIMARY KEY,
  insertion_s    numeric,
  wal_mo         numeric,
  table_mo       numeric,
  index_mo       numeric,
  densite_pct    numeric
);

-- Insère :lignes lignes par lots validés séparément, comme le ferait une application.
CREATE OR REPLACE PROCEDURE remplir(t regclass, total bigint, lot int DEFAULT 10000)
LANGUAGE plpgsql AS $$
DECLARE
  fait bigint := 0;
  debut timestamptz := clock_timestamp();
  wal0 pg_lsn := pg_current_wal_insert_lsn();
BEGIN
  WHILE fait < total LOOP
    EXECUTE format(
      'INSERT INTO %s (n, libelle) SELECT g, ''commande '' || g FROM generate_series($1 + 1, $1 + $2) g', t)
      USING fait, lot;
    fait := fait + lot;
    COMMIT;
  END LOOP;
  INSERT INTO resultat (cle, insertion_s, wal_mo)
  VALUES (t::text,
          round(extract(epoch FROM clock_timestamp() - debut)::numeric, 1),
          round(pg_wal_lsn_diff(pg_current_wal_insert_lsn(), wal0) / 1048576.0, 0));
  COMMIT;
END $$;

CALL remplir('k_bigint',     :lignes);
CALL remplir('k_uuid_v4',    :lignes);
CALL remplir('k_uuid_v7',    :lignes);
CALL remplir('k_uuid_texte', :lignes);

VACUUM ANALYZE k_bigint, k_uuid_v4, k_uuid_v7, k_uuid_texte;

-- Tailles et densité des feuilles de l'index (90 % = index compact, autour de 70 % = index fragmenté).
UPDATE resultat r SET
  table_mo    = round(pg_relation_size(r.cle::regclass) / 1048576.0, 0),
  index_mo    = round(pg_relation_size((r.cle || '_pkey')::regclass) / 1048576.0, 0),
  densite_pct = round((pgstatindex(r.cle || '_pkey')).avg_leaf_density::numeric, 0);

-- Échantillons pour les lectures, mesurées à froid par lecture.sql :
--   point    : 100 000 clés tirées au hasard ;
--   recentes : les 10 000 dernières lignes insérées.
DO $$
DECLARE
  t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['k_bigint', 'k_uuid_v4', 'k_uuid_v7', 'k_uuid_texte'] LOOP
    EXECUTE format('DROP TABLE IF EXISTS %1$I_point, %1$I_recentes', t);
    EXECUTE format('CREATE TABLE %1$I_point AS SELECT id FROM %1$I TABLESAMPLE BERNOULLI (3) ORDER BY random() LIMIT 100000', t);
    EXECUTE format('CREATE TABLE %1$I_recentes AS SELECT id FROM %1$I ORDER BY n DESC LIMIT 10000', t);
    EXECUTE format('ANALYZE %1$I_point, %1$I_recentes', t);
  END LOOP;
END $$;

\echo
\echo 'Résultats pour' :lignes 'lignes'
SELECT cle, insertion_s, wal_mo, table_mo, index_mo, densite_pct
FROM resultat
ORDER BY array_position(ARRAY['k_bigint', 'k_uuid_v4', 'k_uuid_v7', 'k_uuid_texte'], cle);
