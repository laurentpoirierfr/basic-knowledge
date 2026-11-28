-- Démonstration des anomalies de concurrence sur PostgreSQL.
-- Lancé par demo.sh. Deux sessions, A et B, sont ouvertes avec dblink :
-- la session principale les pilote pas à pas, dans un ordre fixé, pour que
-- chaque scénario se rejoue toujours de la même façon. Une troisième
-- connexion, O, remet les données à zéro sans garder de verrou.

\set ON_ERROR_STOP on
SET client_min_messages = warning;
CREATE EXTENSION IF NOT EXISTS dblink;

DROP TABLE IF EXISTS produit, vente, commande, utilisation_promo, resultat CASCADE;

CREATE TABLE produit (
  id       int PRIMARY KEY,
  libelle  text NOT NULL,
  stock    int  NOT NULL CHECK (stock >= 0)
);
CREATE TABLE vente (id serial PRIMARY KEY, produit_id int NOT NULL, session text NOT NULL);
CREATE TABLE commande (id serial PRIMARY KEY, montant numeric(10,2) NOT NULL);
CREATE TABLE utilisation_promo (client_id int NOT NULL, code text NOT NULL, session text NOT NULL);
CREATE TABLE resultat (ordre serial, scenario text, niveau text, resultat text);

-- Exécute une commande sur une session sans interrompre la démonstration :
-- renvoie le statut, ou le message d'erreur.
CREATE OR REPLACE FUNCTION pas(conn text, sql text) RETURNS text
LANGUAGE plpgsql AS $$
DECLARE r text;
BEGIN
  r := dblink_exec(conn, sql, false);
  IF r = 'ERROR' THEN
    RETURN 'erreur : ' || regexp_replace(split_part(dblink_error_message(conn), E'\n', 1), '^ERROR:\s+', '');
  END IF;
  RETURN r;
END $$;

-- Récupère le résultat d'une commande envoyée en asynchrone (qui a pu bloquer).
CREATE OR REPLACE FUNCTION attendre(conn text) RETURNS text
LANGUAGE plpgsql AS $$
DECLARE r text; err text;
BEGIN
  SELECT t.statut INTO r FROM dblink_get_result(conn, false) AS t(statut text);
  err := dblink_error_message(conn);
  PERFORM * FROM dblink_get_result(conn, false) AS t(statut text);  -- vide la file
  IF err IS NOT NULL AND err <> 'OK' AND err <> '' THEN
    RETURN 'erreur : ' || regexp_replace(split_part(err, E'\n', 1), '^ERROR:\s+', '');
  END IF;
  RETURN r;
END $$;

CREATE OR REPLACE FUNCTION ouvrir() RETURNS void LANGUAGE plpgsql AS $$
BEGIN
  PERFORM dblink_disconnect(c) FROM unnest(dblink_get_connections()) c;
  PERFORM dblink_connect('a', 'dbname=postgres user=postgres');
  PERFORM dblink_connect('b', 'dbname=postgres user=postgres');
  PERFORM dblink_connect('o', 'dbname=postgres user=postgres');  -- réinitialisations, hors transaction
END $$;

CREATE OR REPLACE FUNCTION lire_int(conn text, sql text) RETURNS int
LANGUAGE sql AS $$ SELECT v FROM dblink(conn, sql) AS t(v int) $$;

-- ===== Scénario 1 : vente du dernier article, calcul du stock dans l'application =====
CREATE OR REPLACE FUNCTION dernier_article(niveau text) RETURNS text
LANGUAGE plpgsql AS $$
DECLARE sa int; sb int; rb text; cb text;
BEGIN
  PERFORM ouvrir();
  PERFORM pas('o', 'TRUNCATE vente; UPDATE produit SET stock = 1 WHERE id = 1');
  PERFORM pas('a', 'BEGIN ISOLATION LEVEL ' || niveau);
  PERFORM pas('b', 'BEGIN ISOLATION LEVEL ' || niveau);
  sa := lire_int('a', 'SELECT stock FROM produit WHERE id = 1');          -- A lit 1
  sb := lire_int('b', 'SELECT stock FROM produit WHERE id = 1');          -- B lit 1
  PERFORM pas('a', format('UPDATE produit SET stock = %s WHERE id = 1', sa - 1));
  PERFORM pas('a', 'INSERT INTO vente (produit_id, session) VALUES (1, ''A'')');
  PERFORM dblink_send_query('b', format('UPDATE produit SET stock = %s WHERE id = 1', sb - 1));
  PERFORM pg_sleep(0.3);                                                  -- B attend le verrou de A
  PERFORM pas('a', 'COMMIT');
  rb := attendre('b');
  IF rb LIKE 'erreur%' THEN
    PERFORM pas('b', 'ROLLBACK');
  ELSE
    PERFORM pas('b', 'INSERT INTO vente (produit_id, session) VALUES (1, ''B'')');
    cb := pas('b', 'COMMIT');
  END IF;
  RETURN format('%s vente(s), stock final %s ; B : %s',
                (SELECT count(*) FROM vente), (SELECT stock FROM produit WHERE id = 1),
                CASE WHEN rb LIKE 'erreur%' THEN rb ELSE 'vente enregistrée' END);
END $$;

-- ===== Remède 1a : décrément atomique, la base vérifie le stock =====
CREATE OR REPLACE FUNCTION decrement_atomique(niveau text) RETURNS text
LANGUAGE plpgsql AS $$
DECLARE rb text;
BEGIN
  PERFORM ouvrir();
  PERFORM pas('o', 'TRUNCATE vente; UPDATE produit SET stock = 1 WHERE id = 1');
  PERFORM pas('a', 'BEGIN ISOLATION LEVEL ' || niveau);
  PERFORM pas('b', 'BEGIN ISOLATION LEVEL ' || niveau);
  PERFORM pas('a', 'UPDATE produit SET stock = stock - 1 WHERE id = 1 AND stock >= 1');
  PERFORM pas('a', 'INSERT INTO vente (produit_id, session) VALUES (1, ''A'')');
  PERFORM dblink_send_query('b', 'UPDATE produit SET stock = stock - 1 WHERE id = 1 AND stock >= 1');
  PERFORM pg_sleep(0.3);
  PERFORM pas('a', 'COMMIT');
  rb := attendre('b');
  IF rb = 'UPDATE 1' THEN
    PERFORM pas('b', 'INSERT INTO vente (produit_id, session) VALUES (1, ''B'')');
    PERFORM pas('b', 'COMMIT');
  ELSE
    PERFORM pas('b', 'ROLLBACK');
  END IF;
  RETURN format('%s vente(s), stock final %s ; B : %s',
                (SELECT count(*) FROM vente), (SELECT stock FROM produit WHERE id = 1),
                CASE WHEN rb = 'UPDATE 0' THEN 'UPDATE 0, rupture détectée' ELSE rb END);
END $$;

-- ===== Remède 1b : verrou pessimiste, SELECT ... FOR UPDATE =====
CREATE OR REPLACE FUNCTION select_for_update(niveau text) RETURNS text
LANGUAGE plpgsql AS $$
DECLARE sa int; sb int; rb text;
BEGIN
  PERFORM ouvrir();
  PERFORM pas('o', 'TRUNCATE vente; UPDATE produit SET stock = 1 WHERE id = 1');
  PERFORM pas('a', 'BEGIN ISOLATION LEVEL ' || niveau);
  PERFORM pas('b', 'BEGIN ISOLATION LEVEL ' || niveau);
  sa := lire_int('a', 'SELECT stock FROM produit WHERE id = 1 FOR UPDATE');
  PERFORM dblink_send_query('b', 'SELECT stock::text FROM produit WHERE id = 1 FOR UPDATE');
  PERFORM pg_sleep(0.3);                                                  -- B attend le verrou
  PERFORM pas('a', format('UPDATE produit SET stock = %s WHERE id = 1', sa - 1));
  PERFORM pas('a', 'INSERT INTO vente (produit_id, session) VALUES (1, ''A'')');
  PERFORM pas('a', 'COMMIT');
  rb := attendre('b');
  IF rb LIKE 'erreur%' THEN
    PERFORM pas('b', 'ROLLBACK');
  ELSE
    sb := rb::int;
    IF sb >= 1 THEN
      PERFORM pas('b', format('UPDATE produit SET stock = %s WHERE id = 1', sb - 1));
      PERFORM pas('b', 'INSERT INTO vente (produit_id, session) VALUES (1, ''B'')');
      PERFORM pas('b', 'COMMIT');
    ELSE
      PERFORM pas('b', 'ROLLBACK');
    END IF;
  END IF;
  RETURN format('%s vente(s), stock final %s ; B : %s',
                (SELECT count(*) FROM vente), (SELECT stock FROM produit WHERE id = 1),
                CASE WHEN rb LIKE 'erreur%' THEN rb ELSE 'lit le stock ' || rb || ' après l''attente' END);
END $$;

-- ===== Scénario 2 : code promo « une fois par client », vérifier puis insérer =====
CREATE OR REPLACE FUNCTION code_promo(niveau text) RETURNS text
LANGUAGE plpgsql AS $$
DECLARE na int; nb int; ca text; cb text;
BEGIN
  PERFORM ouvrir();
  PERFORM pas('o', 'TRUNCATE utilisation_promo');
  PERFORM pas('a', 'BEGIN ISOLATION LEVEL ' || niveau);
  PERFORM pas('b', 'BEGIN ISOLATION LEVEL ' || niveau);
  na := lire_int('a', 'SELECT count(*)::int FROM utilisation_promo WHERE client_id = 7 AND code = ''BIENVENUE''');
  nb := lire_int('b', 'SELECT count(*)::int FROM utilisation_promo WHERE client_id = 7 AND code = ''BIENVENUE''');
  IF na = 0 THEN PERFORM pas('a', 'INSERT INTO utilisation_promo VALUES (7, ''BIENVENUE'', ''A'')'); END IF;
  IF nb = 0 THEN PERFORM dblink_send_query('b', 'INSERT INTO utilisation_promo VALUES (7, ''BIENVENUE'', ''B'')'); END IF;
  PERFORM pg_sleep(0.3);
  ca := pas('a', 'COMMIT');
  cb := attendre('b');
  IF cb LIKE 'erreur%' THEN
    PERFORM pas('b', 'ROLLBACK');
  ELSE
    cb := pas('b', 'COMMIT');
  END IF;
  RETURN format('code utilisé %s fois ; B : %s',
                (SELECT count(*) FROM utilisation_promo),
                CASE WHEN cb LIKE 'erreur%' THEN cb ELSE 'validée' END);
END $$;

-- ===== Scénario 3 : rapport de ventes, deux lectures dans la même transaction =====
CREATE OR REPLACE FUNCTION rapport(niveau text) RETURNS text
LANGUAGE plpgsql AS $$
DECLARE n1 int; n2 int;
BEGIN
  PERFORM ouvrir();
  PERFORM pas('o', 'TRUNCATE commande; INSERT INTO commande (montant) SELECT 50 FROM generate_series(1, 10)');
  PERFORM pas('a', 'BEGIN ISOLATION LEVEL ' || niveau);
  n1 := lire_int('a', 'SELECT count(*)::int FROM commande');                    -- en-tête du rapport
  PERFORM pas('b', 'INSERT INTO commande (montant) VALUES (80)');               -- B valide une commande
  n2 := lire_int('a', 'SELECT count(*)::int FROM commande');                    -- détail du rapport
  PERFORM pas('a', 'COMMIT');
  RETURN format('1re lecture : %s commandes, 2e lecture : %s commandes', n1, n2);
END $$;

INSERT INTO produit VALUES (1, 'Moulin à café', 1);

-- Chaque scénario est une instruction distincte, validée seule.
INSERT INTO resultat (scenario, niveau, resultat) SELECT '1. dernier article', 'READ COMMITTED', dernier_article('READ COMMITTED');
INSERT INTO resultat (scenario, niveau, resultat) SELECT '1. dernier article', 'REPEATABLE READ', dernier_article('REPEATABLE READ');
INSERT INTO resultat (scenario, niveau, resultat) SELECT '1. dernier article', 'SERIALIZABLE', dernier_article('SERIALIZABLE');
INSERT INTO resultat (scenario, niveau, resultat) SELECT '1a. décrément atomique', 'READ COMMITTED', decrement_atomique('READ COMMITTED');
INSERT INTO resultat (scenario, niveau, resultat) SELECT '1a. décrément atomique', 'REPEATABLE READ', decrement_atomique('REPEATABLE READ');
INSERT INTO resultat (scenario, niveau, resultat) SELECT '1a. décrément atomique', 'SERIALIZABLE', decrement_atomique('SERIALIZABLE');
INSERT INTO resultat (scenario, niveau, resultat) SELECT '1b. SELECT FOR UPDATE', 'READ COMMITTED', select_for_update('READ COMMITTED');
INSERT INTO resultat (scenario, niveau, resultat) SELECT '1b. SELECT FOR UPDATE', 'REPEATABLE READ', select_for_update('REPEATABLE READ');
INSERT INTO resultat (scenario, niveau, resultat) SELECT '1b. SELECT FOR UPDATE', 'SERIALIZABLE', select_for_update('SERIALIZABLE');
INSERT INTO resultat (scenario, niveau, resultat) SELECT '2. code promo', 'READ COMMITTED', code_promo('READ COMMITTED');
INSERT INTO resultat (scenario, niveau, resultat) SELECT '2. code promo', 'REPEATABLE READ', code_promo('REPEATABLE READ');
INSERT INTO resultat (scenario, niveau, resultat) SELECT '2. code promo', 'SERIALIZABLE', code_promo('SERIALIZABLE');
CREATE UNIQUE INDEX utilisation_promo_uq ON utilisation_promo (client_id, code);
INSERT INTO resultat (scenario, niveau, resultat) SELECT '2a. contrainte UNIQUE', 'READ COMMITTED', code_promo('READ COMMITTED');
INSERT INTO resultat (scenario, niveau, resultat) SELECT '2a. contrainte UNIQUE', 'REPEATABLE READ', code_promo('REPEATABLE READ');
INSERT INTO resultat (scenario, niveau, resultat) SELECT '2a. contrainte UNIQUE', 'SERIALIZABLE', code_promo('SERIALIZABLE');
DROP INDEX utilisation_promo_uq;
INSERT INTO resultat (scenario, niveau, resultat) SELECT '3. rapport', 'READ COMMITTED', rapport('READ COMMITTED');
INSERT INTO resultat (scenario, niveau, resultat) SELECT '3. rapport', 'REPEATABLE READ', rapport('REPEATABLE READ');
INSERT INTO resultat (scenario, niveau, resultat) SELECT '3. rapport', 'SERIALIZABLE', rapport('SERIALIZABLE');

\pset format aligned
SELECT scenario, niveau, resultat FROM resultat ORDER BY ordre;
