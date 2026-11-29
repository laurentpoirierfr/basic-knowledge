-- Démonstration du chapitre I.6 : tracer, supprimer, historiser.
-- Lancé par demo.sh, sur PostgreSQL 18.
--
-- Chaque étape est une transaction qui déclare l'utilisateur (app.utilisateur).
-- Pour que les heures soient les mêmes à chaque exécution, la démonstration les
-- fixe aussi (app.horloge) ; en production, horloge() renvoie simplement now().

\set ON_ERROR_STOP on
SET client_min_messages = warning;
SET timezone = 'Europe/Paris';
\pset footer off

DROP TABLE IF EXISTS client, client_historique CASCADE;

-- ===================================================================
-- I.6.1 Tracer qui et quand
-- ===================================================================

-- L'identité vient de l'application, en début de transaction :
--   SET LOCAL app.utilisateur = '<identifiant>';
CREATE OR REPLACE FUNCTION utilisateur() RETURNS text LANGUAGE plpgsql STABLE AS $$
DECLARE u text := nullif(current_setting('app.utilisateur', true), '');
BEGIN
  IF u IS NULL THEN
    RAISE EXCEPTION 'app.utilisateur non défini : qui fait cette modification ?';
  END IF;
  RETURN u;
END $$;

CREATE OR REPLACE FUNCTION horloge() RETURNS timestamptz LANGUAGE sql STABLE AS $$
  SELECT coalesce(nullif(current_setting('app.horloge', true), '')::timestamptz, now())
$$;

-- Une trace : {"par": "<utilisateur>", "le": "<horodatage ISO 8601>"}
CREATE OR REPLACE FUNCTION trace() RETURNS jsonb LANGUAGE sql STABLE AS $$
  SELECT jsonb_build_object('par', utilisateur(), 'le', horloge())
$$;

CREATE OR REPLACE FUNCTION est_trace(t jsonb) RETURNS boolean LANGUAGE sql IMMUTABLE AS $$
  SELECT jsonb_typeof(t) = 'object'
     AND jsonb_typeof(t->'par') = 'string'
     AND coalesce(t->>'le', '') ~ '^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}'
$$;

CREATE TABLE client (
  id        uuid  PRIMARY KEY DEFAULT uuidv7(),
  email     text  NOT NULL,
  nom       text  NOT NULL,
  cree      jsonb NOT NULL,
  modifie   jsonb,
  supprime  jsonb,                        -- NULL : client actif
  CONSTRAINT client_traces CHECK (
    est_trace(cree)
    AND (modifie IS NULL OR est_trace(modifie))
    AND (supprime IS NULL OR est_trace(supprime)))
);

-- Les colonnes de trace sont remplies par la base, jamais par l'application.
CREATE OR REPLACE FUNCTION tracer() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF TG_OP = 'INSERT' THEN
    NEW.cree := trace();
    NEW.modifie := NULL;
    NEW.supprime := NULL;
  ELSE
    NEW.cree := OLD.cree;                                   -- la création ne change jamais
    IF OLD.supprime IS NULL AND NEW.supprime IS NOT NULL THEN
      NEW.supprime := trace();                              -- suppression logique
    ELSIF OLD.supprime IS NOT NULL AND NEW.supprime IS NULL THEN
      NEW.modifie := trace();                               -- restauration
    ELSE
      NEW.supprime := OLD.supprime;
      NEW.modifie := trace();                               -- modification
    END IF;
  END IF;
  RETURN NEW;
END $$;

CREATE TRIGGER client_tracer BEFORE INSERT OR UPDATE ON client
  FOR EACH ROW EXECUTE FUNCTION tracer();

-- ===================================================================
-- I.6.2 Supprimer, logiquement ou physiquement
-- ===================================================================

-- Un DELETE devient une suppression logique, sauf demande explicite.
CREATE OR REPLACE FUNCTION supprimer_logiquement() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF current_setting('app.suppression_physique', true) = 'on' THEN
    RETURN OLD;                                             -- suppression physique autorisée
  END IF;
  UPDATE client SET supprime = '{}' WHERE id = OLD.id AND supprime IS NULL;
  RETURN NULL;                                              -- annule le DELETE
END $$;

CREATE TRIGGER client_supprimer BEFORE DELETE ON client
  FOR EACH ROW EXECUTE FUNCTION supprimer_logiquement();

-- L'unicité ne vaut que pour les clients actifs.
CREATE UNIQUE INDEX client_email_actif ON client (lower(email)) WHERE supprime IS NULL;

-- Ce que l'application lit par défaut.
CREATE VIEW client_actif AS
  SELECT id, email, nom, cree, modifie FROM client WHERE supprime IS NULL;

-- ===================================================================
-- I.6.3 Historiser
-- ===================================================================

CREATE TABLE client_historique (
  id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  client_id  uuid        NOT NULL,
  operation  text        NOT NULL,
  par        text        NOT NULL,
  le         timestamptz NOT NULL,
  donnees    jsonb                       -- état après l'opération ; NULL après un effacement
);
CREATE INDEX client_historique_client_le ON client_historique (client_id, le);

CREATE OR REPLACE FUNCTION historiser() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE op text;
BEGIN
  IF TG_OP = 'DELETE' THEN
    -- Suppression physique : on garde qui et quand, pas le contenu.
    INSERT INTO client_historique (client_id, operation, par, le, donnees)
    VALUES (OLD.id, 'suppression physique', utilisateur(), horloge(), NULL);
    RETURN OLD;
  END IF;
  op := CASE
    WHEN TG_OP = 'INSERT' THEN 'création'
    WHEN OLD.supprime IS NULL AND NEW.supprime IS NOT NULL THEN 'suppression logique'
    WHEN OLD.supprime IS NOT NULL AND NEW.supprime IS NULL THEN 'restauration'
    ELSE 'modification' END;
  INSERT INTO client_historique (client_id, operation, par, le, donnees)
  VALUES (NEW.id, op, utilisateur(), horloge(),
          to_jsonb(NEW) - 'id' - 'cree' - 'modifie' - 'supprime');
  RETURN NEW;
END $$;

CREATE TRIGGER client_historiser AFTER INSERT OR UPDATE OR DELETE ON client
  FOR EACH ROW EXECUTE FUNCTION historiser();

-- L'état d'un client à une date donnée.
CREATE OR REPLACE FUNCTION client_au(p_id uuid, p_le timestamptz) RETURNS jsonb
LANGUAGE sql STABLE AS $$
  SELECT donnees || jsonb_build_object('operation', operation, 'par', par, 'le', le)
  FROM client_historique
  WHERE client_id = p_id AND le <= p_le
  ORDER BY le DESC, id DESC
  LIMIT 1
$$;

-- ===================================================================
-- Le scénario
-- ===================================================================

\echo '=== 1. Sans utilisateur déclaré, la base refuse d''écrire'
\set ON_ERROR_STOP off
INSERT INTO client (email, nom) VALUES ('anonyme@exemple.fr', 'Anonyme');
\set ON_ERROR_STOP on

\echo
\echo '=== 2. Alice crée la fiche à 9 h, Bob la modifie à 9 h 30 puis à 10 h 15'
BEGIN;
SET LOCAL app.utilisateur = 'alice'; SET LOCAL app.horloge = '2026-11-29 09:00+01';
INSERT INTO client (email, nom) VALUES ('ana@exemple.fr', 'Ana Martin');
COMMIT;
BEGIN;
SET LOCAL app.utilisateur = 'bob'; SET LOCAL app.horloge = '2026-11-29 09:30+01';
UPDATE client SET nom = 'Ana Martin-Durand' WHERE email = 'ana@exemple.fr';
COMMIT;
BEGIN;
SET LOCAL app.utilisateur = 'bob'; SET LOCAL app.horloge = '2026-11-29 10:15+01';
-- Tentative de réécrire la création : ignorée par le déclencheur
UPDATE client SET email = 'ana.durand@exemple.fr', cree = '{"par": "bob", "le": "2020-01-01T00:00:00"}'
WHERE email = 'ana@exemple.fr';
COMMIT;
\x on
SELECT email, nom, cree, modifie, supprime FROM client;
\x off

\echo
\echo '=== 3. Alice supprime la fiche à 11 h : le DELETE devient une suppression logique'
BEGIN;
SET LOCAL app.utilisateur = 'alice'; SET LOCAL app.horloge = '2026-11-29 11:00+01';
DELETE FROM client WHERE email = 'ana.durand@exemple.fr';
COMMIT;
SELECT email, supprime FROM client;
SELECT count(*) AS clients_actifs FROM client_actif;

\echo
\echo '=== 4. Ana revient à 11 h 05 avec le même e-mail : accepté, l''ancienne fiche est supprimée'
BEGIN;
SET LOCAL app.utilisateur = 'alice'; SET LOCAL app.horloge = '2026-11-29 11:05+01';
INSERT INTO client (email, nom) VALUES ('ana.durand@exemple.fr', 'Ana Durand');
COMMIT;
\echo '--- un second client actif avec le même e-mail est refusé'
\set ON_ERROR_STOP off
BEGIN;
SET LOCAL app.utilisateur = 'alice'; SET LOCAL app.horloge = '2026-11-29 11:06+01';
INSERT INTO client (email, nom) VALUES ('Ana.Durand@exemple.fr', 'Doublon');
COMMIT;
\set ON_ERROR_STOP on
SELECT email, nom, cree->>'le' AS cree_le, supprime IS NOT NULL AS supprime FROM client ORDER BY cree->>'le';

\echo
\echo '=== 5. L''historique de la première fiche, et son état à 10 h'
SELECT operation, par, to_char(le, 'HH24:MI') AS heure,
       donnees->>'nom' AS nom, donnees->>'email' AS email
FROM client_historique
WHERE client_id = (SELECT id FROM client ORDER BY cree->>'le' LIMIT 1)
ORDER BY le, id;
SELECT jsonb_pretty(client_au((SELECT id FROM client ORDER BY cree->>'le' LIMIT 1),
                              '2026-11-29 10:00+01')) AS etat_a_10h;

\echo
\echo '=== 6. Effacement RGPD de la première fiche, à 12 h'
BEGIN;
SET LOCAL app.utilisateur = 'dpo'; SET LOCAL app.horloge = '2026-11-29 12:00+01';
SET LOCAL app.suppression_physique = 'on';
CREATE TEMP TABLE a_effacer ON COMMIT DROP AS
  SELECT id FROM client WHERE supprime IS NOT NULL;
DELETE FROM client WHERE id IN (SELECT id FROM a_effacer);
-- Le contenu des versions passées est effacé aussi ; il reste qui a fait quoi, et quand.
UPDATE client_historique SET donnees = NULL WHERE client_id IN (SELECT id FROM a_effacer);
COMMIT;
SELECT count(*) AS fiches_restantes FROM client;
SELECT operation, par, to_char(le, 'HH24:MI') AS heure, donnees
FROM client_historique
WHERE client_id NOT IN (SELECT id FROM client)
ORDER BY le, id;
SELECT count(*) AS mentions_de_ana_martin
FROM client_historique WHERE donnees::text ILIKE '%martin%';
