-- Démonstration : un paiement rejoué, avec et sans clé d'idempotence.
-- Lancé par demo.sh. Le traitement « serveur » est la fonction payer_*().
-- Deux sessions, A et B, l'appellent comme deux requêtes HTTP ; la session
-- principale les pilote pas à pas avec dblink, et O remet les données à zéro.
\set ON_ERROR_STOP on
SET client_min_messages = warning;
CREATE EXTENSION IF NOT EXISTS dblink;

DROP TABLE IF EXISTS commande, cle_idempotence, resultat CASCADE;

CREATE TABLE commande (
  id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  client_id  int     NOT NULL,
  panier     jsonb   NOT NULL,
  montant    numeric(10,2) NOT NULL
);

CREATE TABLE cle_idempotence (
  client_id  int         NOT NULL,
  cle        text        NOT NULL,
  empreinte  bytea       NOT NULL,           -- empreinte de la requête
  reponse    jsonb,                          -- réponse renvoyée la première fois
  cree_le    timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (client_id, cle)
);

CREATE TABLE resultat (ordre serial, scenario text, appel text, reponse text, commandes bigint);

-- Traitement sans protection : chaque appel crée une commande.
CREATE OR REPLACE FUNCTION payer_sans_cle(p_client int, p_panier jsonb) RETURNS jsonb
LANGUAGE plpgsql AS $$
DECLARE v_id bigint; v_montant numeric(10,2);
BEGIN
  SELECT sum((l->>'prix')::numeric * (l->>'quantite')::int) INTO v_montant
  FROM jsonb_array_elements(p_panier) l;
  INSERT INTO commande (client_id, panier, montant) VALUES (p_client, p_panier, v_montant)
  RETURNING id INTO v_id;
  RETURN jsonb_build_object('statut', 201, 'commande', v_id, 'montant', v_montant);
END $$;

-- Traitement idempotent : la clé est enregistrée dans la même transaction que la commande.
CREATE OR REPLACE FUNCTION payer_avec_cle(p_client int, p_cle text, p_panier jsonb) RETURNS jsonb
LANGUAGE plpgsql AS $$
DECLARE
  v_empreinte bytea := sha256(convert_to(p_panier::text, 'UTF8'));
  v_connue    bytea;
  v_reponse   jsonb;
BEGIN
  -- Réserve la clé. Si une autre transaction l'a réservée sans avoir encore validé,
  -- cette instruction attend son issue (comme au chapitre I.3).
  INSERT INTO cle_idempotence (client_id, cle, empreinte)
  VALUES (p_client, p_cle, v_empreinte)
  ON CONFLICT DO NOTHING;

  IF FOUND THEN                                     -- première fois : on traite
    v_reponse := payer_sans_cle(p_client, p_panier);
    UPDATE cle_idempotence SET reponse = v_reponse WHERE client_id = p_client AND cle = p_cle;
    RETURN v_reponse;
  END IF;

  SELECT empreinte, reponse INTO v_connue, v_reponse
  FROM cle_idempotence WHERE client_id = p_client AND cle = p_cle;

  IF v_connue <> v_empreinte THEN                   -- même clé, autre requête
    RETURN jsonb_build_object('statut', 422, 'erreur', 'clé déjà utilisée pour une autre requête');
  END IF;
  RETURN v_reponse || '{"rejeu": true}';            -- même requête : même réponse
END $$;

CREATE OR REPLACE FUNCTION ouvrir() RETURNS void LANGUAGE plpgsql AS $$
BEGIN
  PERFORM dblink_disconnect(c) FROM unnest(dblink_get_connections()) c;
  PERFORM dblink_connect('a', 'dbname=postgres user=postgres');
  PERFORM dblink_connect('b', 'dbname=postgres user=postgres');
  PERFORM dblink_connect('o', 'dbname=postgres user=postgres');
  PERFORM dblink_exec('o', 'TRUNCATE commande, cle_idempotence RESTART IDENTITY');
END $$;

-- Appel synchrone : une requête complète (BEGIN, traitement, COMMIT) sur une session.
CREATE OR REPLACE FUNCTION requete(conn text, appel text) RETURNS text
LANGUAGE plpgsql AS $$
DECLARE r text;
BEGIN
  SELECT t.r INTO r FROM dblink(conn, 'SELECT ' || appel || '::text') AS t(r text);
  RETURN r;
END $$;

CREATE OR REPLACE FUNCTION nb_commandes() RETURNS bigint LANGUAGE sql AS
$$ SELECT v FROM dblink('o', 'SELECT count(*) FROM commande') AS t(v bigint) $$;

-- Panier de la démonstration
\set panier '''[{"produit": 1, "prix": 39.90, "quantite": 1}]''::jsonb'
\set autre  '''[{"produit": 1, "prix": 39.90, "quantite": 2}]''::jsonb'

-- ===== 1. La réponse se perd, le client rejoue sans clé =====
\o /dev/null
SELECT ouvrir();
\o
INSERT INTO resultat (scenario, appel, reponse)
  SELECT '1. rejeu sans clé', 'appel 1', requete('a', format('payer_sans_cle(7, %s)', :'panier'));
INSERT INTO resultat (scenario, appel, reponse, commandes)
  SELECT '1. rejeu sans clé', 'rejeu', requete('a', format('payer_sans_cle(7, %s)', :'panier')), nb_commandes();

-- ===== 2. La réponse se perd, le client rejoue avec la même clé =====
\o /dev/null
SELECT ouvrir();
\o
INSERT INTO resultat (scenario, appel, reponse)
  SELECT '2. rejeu avec clé', 'appel 1', requete('a', format('payer_avec_cle(7, %L, %s)', 'k-0193a1', :'panier'));
INSERT INTO resultat (scenario, appel, reponse, commandes)
  SELECT '2. rejeu avec clé', 'rejeu', requete('a', format('payer_avec_cle(7, %L, %s)', 'k-0193a1', :'panier')), nb_commandes();

-- ===== 3. Double clic : deux requêtes simultanées, sans clé, puis avec clé =====
CREATE OR REPLACE FUNCTION double_clic(appel text) RETURNS TABLE (appel_ text, reponse text)
LANGUAGE plpgsql AS $$
DECLARE ra text; rb text;
BEGIN
  PERFORM dblink_exec('a', 'BEGIN');
  PERFORM dblink_exec('b', 'BEGIN');
  SELECT t.r INTO ra FROM dblink('a', 'SELECT ' || appel || '::text') AS t(r text);  -- A traite, sans valider
  PERFORM dblink_send_query('b', 'SELECT ' || appel || '::text');                    -- B arrive pendant ce temps
  PERFORM pg_sleep(0.3);
  PERFORM dblink_exec('a', 'COMMIT');
  SELECT t.r INTO rb FROM dblink_get_result('b') AS t(r text);
  PERFORM * FROM dblink_get_result('b') AS t(r text);
  PERFORM dblink_exec('b', 'COMMIT');
  RETURN QUERY VALUES ('requête A', ra), ('requête B', rb);
END $$;

\o /dev/null
SELECT ouvrir();
\o
INSERT INTO resultat (scenario, appel, reponse)
  SELECT '3. double clic sans clé', d.appel_, d.reponse
  FROM double_clic(format('payer_sans_cle(7, %s)', :'panier')) d;
UPDATE resultat SET commandes = nb_commandes() WHERE ordre = (SELECT max(ordre) FROM resultat);

\o /dev/null
SELECT ouvrir();
\o
INSERT INTO resultat (scenario, appel, reponse)
  SELECT '4. double clic avec clé', d.appel_, d.reponse
  FROM double_clic(format('payer_avec_cle(7, %L, %s)', 'k-0193b2', :'panier')) d;
UPDATE resultat SET commandes = nb_commandes() WHERE ordre = (SELECT max(ordre) FROM resultat);

-- ===== 5. Même clé, autre panier : erreur du client, refusée =====
\o /dev/null
SELECT ouvrir();
\o
INSERT INTO resultat (scenario, appel, reponse)
  SELECT '5. même clé, autre panier', 'appel 1', requete('a', format('payer_avec_cle(7, %L, %s)', 'k-0193c3', :'panier'));
INSERT INTO resultat (scenario, appel, reponse, commandes)
  SELECT '5. même clé, autre panier', 'appel 2', requete('a', format('payer_avec_cle(7, %L, %s)', 'k-0193c3', :'autre')), nb_commandes();

\pset footer off
\o /dev/null
SELECT dblink_disconnect(c) FROM unnest(dblink_get_connections()) c;
\o
SELECT scenario, appel, reponse, coalesce(commandes::text, '') AS "commandes créées"
FROM resultat ORDER BY ordre;
