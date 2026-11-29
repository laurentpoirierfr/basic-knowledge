-- Démonstration du chapitre I.7 : instants, fuseaux, heure d'été, et l'argent en SQL.
-- Lancé par demo.sh, sur PostgreSQL 18. Les dates sont fixées : les résultats
-- sont les mêmes à chaque exécution.

\set ON_ERROR_STOP on
SET client_min_messages = warning;
\pset footer off

DROP TABLE IF EXISTS commande, journal;

-- ===================================================================
\echo '=== 1. Un instant, trois affichages'
-- ===================================================================
CREATE TABLE commande (
  id         int PRIMARY KEY,
  passee_le  timestamptz NOT NULL           -- un instant, sans ambiguïté
);
INSERT INTO commande VALUES
  (1, '2026-11-28 23:50:00+01'),
  (2, '2026-11-29 00:30:00+01'),
  (3, '2026-11-29 23:30:00+01');

SET timezone = 'Europe/Paris';
SELECT id, passee_le AS "affiché à Paris" FROM commande WHERE id = 2;
SET timezone = 'UTC';
SELECT id, passee_le AS "affiché en UTC" FROM commande WHERE id = 2;
SET timezone = 'America/New_York';
SELECT id, passee_le AS "affiché à New York" FROM commande WHERE id = 2;

-- ===================================================================
\echo
\echo '=== 2. timestamp sans fuseau : le même instant, deux valeurs'
-- ===================================================================
-- Deux serveurs écrivent la même commande, l'un réglé en UTC, l'autre à Paris.
CREATE TABLE journal (serveur text, passee_le timestamp);   -- sans fuseau
SET timezone = 'UTC';
INSERT INTO journal VALUES ('serveur en UTC',   '2026-11-29 00:30:00+01'::timestamptz);
SET timezone = 'Europe/Paris';
INSERT INTO journal VALUES ('serveur à Paris',  '2026-11-29 00:30:00+01'::timestamptz);
SELECT serveur, passee_le, passee_le::date AS "jour" FROM journal;

-- ===================================================================
\echo
\echo '=== 3. Les ventes du jour dépendent du fuseau de la session'
-- ===================================================================
SET timezone = 'UTC';
SELECT 'session en UTC' AS session, passee_le::date AS jour, count(*) AS commandes
FROM commande GROUP BY 2 ORDER BY 2;
SET timezone = 'Europe/Paris';
SELECT 'session à Paris' AS session, passee_le::date AS jour, count(*) AS commandes
FROM commande GROUP BY 2 ORDER BY 2;
\echo '--- en nommant le fuseau métier, le résultat ne dépend plus de la session'
SET timezone = 'UTC';
SELECT (passee_le AT TIME ZONE 'Europe/Paris')::date AS jour, count(*) AS commandes
FROM commande GROUP BY 1 ORDER BY 1;

-- ===================================================================
\echo
\echo '=== 4. L''heure d''été : le 29 mars 2026 à Paris'
-- ===================================================================
SET timezone = 'Europe/Paris';
SELECT '2026-03-30 00:00'::timestamptz - '2026-03-29 00:00'::timestamptz AS "durée du 29 mars",
       '2026-10-26 00:00'::timestamptz - '2026-10-25 00:00'::timestamptz AS "durée du 25 octobre";
\echo '--- un rappel quotidien à 9 h, la veille du changement d''heure'
SELECT '2026-03-28 09:00'::timestamptz                       AS "rappel du 28",
       '2026-03-28 09:00'::timestamptz + interval '1 day'    AS "+ 1 day",
       '2026-03-28 09:00'::timestamptz + interval '24 hours' AS "+ 24 hours";
\echo '--- 2 h 30 n''existe pas le 29 mars, et existe deux fois le 25 octobre'
SELECT '2026-03-29 02:30'::timestamptz AS "29 mars, 2 h 30 saisi",
       '2026-10-25 02:30'::timestamptz AS "25 octobre, 2 h 30 saisi";

-- ===================================================================
\echo
\echo '=== 5. Dates métier : des jours, pas des instants'
-- ===================================================================
SELECT date '2026-01-31' + interval '1 month'                       AS "31 janvier + 1 mois",
       (date_trunc('month', date '2026-02-10') + interval '1 month - 1 day')::date
                                                                    AS "fin de février",
       date '2026-12-24' - date '2026-11-29'                        AS "jours avant Noël";

-- ===================================================================
\echo
\echo '=== 6. Et l''argent en SQL : float8 ou numeric'
-- ===================================================================
SELECT 0.1::float8 + 0.2::float8 = 0.3::float8   AS "float8 : 0,1 + 0,2 = 0,3 ?",
       0.1::numeric + 0.2::numeric = 0.3::numeric AS "numeric : 0,1 + 0,2 = 0,3 ?";
SELECT sum(0.10::float8)          AS "1 000 000 × 0,10 en float8",
       sum(0.10::numeric(12,2))   AS "en numeric(12,2)"
FROM generate_series(1, 1000000);
