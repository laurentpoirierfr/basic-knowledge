-- Banc d'essai du chapitre I.8 : ce que change un index, et lequel.
-- Lancé par bench.sh, sur PostgreSQL 18.
--
-- Une table de 2 millions de commandes, 100 000 clients, deux ans d'historique.
-- Pour chaque variante : le plan choisi, l'index utilisé, le nombre de pages
-- lues (en cache ou sur disque) et la durée, meilleure de 5 exécutions.

\set ON_ERROR_STOP on
SET client_min_messages = warning;
SET timezone = 'Europe/Paris';
SET max_parallel_workers_per_gather = 0;   -- des plans simples, comparables
\pset footer off
\o /dev/null
SELECT setseed(0.8);
\o

DROP TABLE IF EXISTS commande, mesure CASCADE;

CREATE TABLE commande (
  id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  client_id  int           NOT NULL,
  statut     text          NOT NULL,
  passee_le  timestamptz   NOT NULL,
  montant    numeric(10,2) NOT NULL,
  email      text          NOT NULL
);

INSERT INTO commande (client_id, statut, passee_le, montant, email)
SELECT 1 + (random() * 99999)::int,
       CASE WHEN r < 0.90 THEN 'LIVREE' WHEN r < 0.97 THEN 'EXPEDIEE'
            WHEN r < 0.99 THEN 'ANNULEE' ELSE 'EN_ATTENTE' END,
       timestamptz '2026-11-29 12:00' - random() * interval '730 days',
       round((5 + random() * 195)::numeric, 2),
       'client' || g || '@exemple.fr'
FROM generate_series(1, 2000000) g,
     LATERAL (SELECT random() + g * 0 AS r) x;   -- dépend de g : un tirage par ligne
VACUUM ANALYZE commande;

CREATE TABLE mesure (ordre serial, variante text, plan text, pages bigint, recherches text, duree_ms numeric);

-- Exécute la requête 5 fois ; garde le plan, les pages et la meilleure durée.
CREATE OR REPLACE FUNCTION mesurer(variante text, requete text) RETURNS void
LANGUAGE plpgsql AS $$
DECLARE p json; meilleure numeric := 1e9; noeud json; plan_txt text;
BEGIN
  FOR i IN 1..5 LOOP
    EXECUTE 'EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) ' || requete INTO p;
    meilleure := least(meilleure, (p->0->>'Execution Time')::numeric);
  END LOOP;
  -- Le premier nœud qui lit une table ou un index, en descendant le plan
  noeud := p->0->'Plan';
  WHILE noeud->>'Relation Name' IS NULL AND noeud->>'Index Name' IS NULL
        AND noeud->'Plans' IS NOT NULL LOOP
    noeud := noeud->'Plans'->0;
  END LOOP;
  plan_txt := noeud->>'Node Type' || coalesce(' (' || (noeud->>'Index Name') || ')', '');
  INSERT INTO mesure (variante, plan, pages, recherches, duree_ms)
  VALUES (variante, plan_txt,
          (p->0->'Plan'->>'Shared Hit Blocks')::bigint + (p->0->'Plan'->>'Shared Read Blocks')::bigint,
          noeud->>'Index Searches',
          round(meilleure, 2));
END $$;

\o /dev/null
-- La requête de l'écran « mes commandes » : les 10 dernières d'un client
\set derniere 'SELECT id, passee_le, montant FROM commande WHERE client_id = 4242 ORDER BY passee_le DESC LIMIT 10'

-- ===== I.8.1 : sans index, puis avec =====
SELECT mesurer('1. sans index sur client_id', :'derniere');
CREATE INDEX commande_client ON commande (client_id);
SELECT mesurer('2. index (client_id)', :'derniere');
DROP INDEX commande_client;

-- ===== I.8.2 : l'ordre des colonnes =====
CREATE INDEX commande_date_client ON commande (passee_le, client_id);
SELECT mesurer('3. index (passee_le, client_id)', :'derniere');
DROP INDEX commande_date_client;
CREATE INDEX commande_client_date ON commande (client_id, passee_le);
SELECT mesurer('4. index (client_id, passee_le)', :'derniere');
\o
\echo 'EXPLAIN de « mes commandes » avec l''index (client_id, passee_le) :'
EXPLAIN (ANALYZE, BUFFERS, COSTS OFF, TIMING OFF, SUMMARY OFF)
SELECT id, passee_le, montant FROM commande WHERE client_id = 4242 ORDER BY passee_le DESC LIMIT 10;
\echo 'Hauteur des index (niveaux sous la racine, puis pages) :'
CREATE EXTENSION IF NOT EXISTS pageinspect;
SELECT 'commande_client_date' AS index, level AS niveaux_sous_la_racine,
       pg_relation_size('commande_client_date') / 8192 AS pages
FROM bt_metap('commande_client_date');
\echo
\o /dev/null

-- Skip scan (PostgreSQL 18) : un index dont la première colonne n'est pas filtrée
CREATE INDEX commande_statut_date ON commande (statut, passee_le);
SELECT mesurer('5. skip scan : (statut, passee_le) sans statut',
  'SELECT count(*) FROM commande WHERE passee_le >= timestamptz ''2026-11-28 12:00''');
DROP INDEX commande_statut_date;

-- ===== I.8.3 : couvrant, partiel, expression =====
DROP INDEX commande_client_date;
CREATE INDEX commande_client_date_incl ON commande (client_id, passee_le) INCLUDE (montant);
VACUUM commande;   -- la carte de visibilité permet de ne pas lire la table
SELECT mesurer('6. index couvrant INCLUDE (montant)',
  'SELECT passee_le, montant FROM commande WHERE client_id = 4242 ORDER BY passee_le DESC LIMIT 10');

-- La file du back-office : les 20 commandes en attente les plus anciennes
\set file 'SELECT id, passee_le FROM commande WHERE statut = ''EN_ATTENTE'' ORDER BY passee_le LIMIT 20'
SELECT mesurer('7. file d''attente, sans index', :'file');
CREATE INDEX commande_statut ON commande (statut);
SELECT mesurer('8. file d''attente, index (statut)', :'file');
SELECT mesurer('9. montant des LIVREE (90 %), index (statut)',
  'SELECT sum(montant) FROM commande WHERE statut = ''LIVREE''');
DROP INDEX commande_statut;
CREATE INDEX commande_en_attente ON commande (passee_le) WHERE statut = 'EN_ATTENTE';
SELECT mesurer('10. file d''attente, index partiel', :'file');
CREATE INDEX commande_statut ON commande (statut);   -- pour comparer les tailles

CREATE INDEX commande_email ON commande (email);
SELECT mesurer('11. lower(email) = …, index sur email', 'SELECT id FROM commande WHERE lower(email) = ''client4242@exemple.fr''');
CREATE INDEX commande_email_lower ON commande (lower(email));
SELECT mesurer('12. lower(email) = …, index sur lower(email)', 'SELECT id FROM commande WHERE lower(email) = ''client4242@exemple.fr''');

CREATE INDEX commande_date ON commande (passee_le);
SELECT mesurer('13. passee_le::date = …, fonction sur la colonne',
  'SELECT count(*) FROM commande WHERE passee_le::date = date ''2026-11-28''');
SELECT mesurer('14. passee_le dans [28/11, 29/11[, intervalle',
  'SELECT count(*) FROM commande WHERE passee_le >= timestamptz ''2026-11-28'' AND passee_le < timestamptz ''2026-11-29''');

\o
\echo 'Répartition des statuts :'
SELECT statut, count(*) AS commandes FROM commande GROUP BY 1 ORDER BY 2 DESC;
\echo
\echo 'Plans, pages lues et durée (meilleure de 5) :'
SELECT variante, plan, pages, coalesce(recherches, '') AS "recherches", duree_ms AS "durée (ms)"
FROM mesure ORDER BY ordre;

\echo
\echo 'Taille des index :'
SELECT relname AS index, pg_size_pretty(pg_relation_size(oid)) AS taille
FROM pg_class WHERE relname IN ('commande_pkey', 'commande_client_date_incl', 'commande_statut',
                                'commande_en_attente', 'commande_email', 'commande_email_lower', 'commande_date')
ORDER BY pg_relation_size(oid) DESC;

-- ===== Le coût à l'écriture =====
CREATE OR REPLACE FUNCTION chrono_insertion() RETURNS numeric LANGUAGE plpgsql AS $$
DECLARE debut timestamptz := clock_timestamp();
BEGIN
  INSERT INTO commande (client_id, statut, passee_le, montant, email)
  SELECT 1 + (g % 99999), 'EN_ATTENTE', timestamptz '2026-11-29 12:00', 10, 'nouveau' || g || '@exemple.fr'
  FROM generate_series(1, 100000) g;
  RETURN round((extract(epoch FROM clock_timestamp() - debut) * 1000)::numeric, 0);
END $$;

\echo
\echo 'Insertion de 100 000 commandes :'
SELECT (SELECT count(*) FROM pg_index WHERE indrelid = 'commande'::regclass) AS index_sur_la_table,
       chrono_insertion() AS "durée (ms)";
DROP INDEX commande_client_date_incl, commande_statut, commande_en_attente,
           commande_email, commande_email_lower, commande_date;
SELECT (SELECT count(*) FROM pg_index WHERE indrelid = 'commande'::regclass) AS index_sur_la_table,
       chrono_insertion() AS "durée (ms)";
