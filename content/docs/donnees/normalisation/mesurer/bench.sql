-- Banc d'essai du chapitre I.5 : une requête de tableau de bord, normalisée ou dénormalisée.
-- Lancé par bench.sh, sur PostgreSQL 18.
--
-- Requête mesurée : le chiffre d'affaires par catégorie sur les 30 derniers jours.
--   A. modèle normalisé : jointure ligne_commande → commande → produit → categorie ;
--   B. vue matérialisée ca_jour_categorie, rafraîchie à la demande ;
--   C. table de synthèse ca_jour_categorie_tr, tenue à jour par un déclencheur.
-- On mesure aussi ce que coûte chaque variante à l'écriture.

\set ON_ERROR_STOP on
SET client_min_messages = warning;
\pset footer off
\o /dev/null
SELECT setseed(0.42);
\o

DROP TABLE IF EXISTS categorie, produit, client, commande, ligne_commande,
                     ca_jour_categorie_tr, mesure CASCADE;
DROP MATERIALIZED VIEW IF EXISTS ca_jour_categorie;

CREATE TABLE categorie (id int PRIMARY KEY, nom text NOT NULL);
CREATE TABLE produit (
  id int PRIMARY KEY, categorie_id int NOT NULL REFERENCES categorie(id),
  libelle text NOT NULL, prix numeric(10,2) NOT NULL);
CREATE TABLE client (id int PRIMARY KEY, nom text NOT NULL);
CREATE TABLE commande (
  id bigint PRIMARY KEY, client_id int NOT NULL REFERENCES client(id),
  passee_le timestamptz NOT NULL);
CREATE TABLE ligne_commande (
  commande_id bigint NOT NULL REFERENCES commande(id),
  numero int NOT NULL, produit_id int NOT NULL REFERENCES produit(id),
  quantite int NOT NULL, prix_unitaire numeric(10,2) NOT NULL,
  PRIMARY KEY (commande_id, numero));
CREATE TABLE mesure (ordre serial, variante text, operation text, duree_ms numeric);

-- Données : 20 catégories, 2 000 produits, 50 000 clients,
-- 500 000 commandes sur un an, environ 1,5 million de lignes.
INSERT INTO categorie SELECT g, 'Catégorie ' || g FROM generate_series(1, 20) g;
INSERT INTO produit SELECT g, 1 + g % 20, 'Produit ' || g, round((5 + random() * 195)::numeric, 2)
  FROM generate_series(1, 2000) g;
INSERT INTO client SELECT g, 'Client ' || g FROM generate_series(1, 50000) g;
INSERT INTO commande SELECT g, 1 + (random() * 49999)::int,
  now() - random() * interval '365 days' FROM generate_series(1, 500000) g;
INSERT INTO ligne_commande
  SELECT c.id, n, 1 + (random() * 1999)::int, 1 + (random() * 2)::int, 0
  FROM commande c, generate_series(1, 1 + (c.id % 5)::int) n;
UPDATE ligne_commande l SET prix_unitaire = p.prix FROM produit p WHERE p.id = l.produit_id;
CREATE INDEX commande_passee_le ON commande (passee_le);
VACUUM ANALYZE;

-- Mesure : meilleure durée d'exécution sur 5 passages (cache chaud).
CREATE OR REPLACE FUNCTION chrono(requete text, passages int DEFAULT 5) RETURNS numeric
LANGUAGE plpgsql AS $$
DECLARE meilleure numeric := 1e12; debut timestamptz;
BEGIN
  FOR i IN 1..passages LOOP
    debut := clock_timestamp();
    EXECUTE requete;
    meilleure := least(meilleure, extract(epoch FROM clock_timestamp() - debut) * 1000);
  END LOOP;
  RETURN round(meilleure, 1);
END $$;

-- ===== A. Modèle normalisé =====
INSERT INTO mesure (variante, operation, duree_ms) SELECT 'A. normalisé', 'lecture du tableau de bord', chrono($q$
  SELECT c.nom, sum(l.quantite * l.prix_unitaire)
  FROM ligne_commande l
  JOIN commande co ON co.id = l.commande_id
  JOIN produit p   ON p.id = l.produit_id
  JOIN categorie c ON c.id = p.categorie_id
  WHERE co.passee_le >= now() - interval '30 days'
  GROUP BY c.nom
$q$);

-- ===== B. Vue matérialisée =====
CREATE MATERIALIZED VIEW ca_jour_categorie AS
  SELECT date_trunc('day', co.passee_le) AS jour, p.categorie_id,
         sum(l.quantite * l.prix_unitaire) AS ca
  FROM ligne_commande l
  JOIN commande co ON co.id = l.commande_id
  JOIN produit p   ON p.id = l.produit_id
  GROUP BY 1, 2;
CREATE UNIQUE INDEX ca_jour_categorie_uq ON ca_jour_categorie (jour, categorie_id);
ANALYZE ca_jour_categorie;

INSERT INTO mesure (variante, operation, duree_ms) SELECT 'B. vue matérialisée', 'lecture du tableau de bord', chrono($q$
  SELECT c.nom, sum(v.ca)
  FROM ca_jour_categorie v JOIN categorie c ON c.id = v.categorie_id
  WHERE v.jour >= date_trunc('day', now() - interval '30 days')
  GROUP BY c.nom
$q$);
INSERT INTO mesure (variante, operation, duree_ms)
  SELECT 'B. vue matérialisée', 'rafraîchissement complet', chrono('REFRESH MATERIALIZED VIEW ca_jour_categorie', 3);
INSERT INTO mesure (variante, operation, duree_ms)
  SELECT 'B. vue matérialisée', 'rafraîchissement CONCURRENTLY', chrono('REFRESH MATERIALIZED VIEW CONCURRENTLY ca_jour_categorie', 3);

-- ===== C. Table de synthèse tenue par un déclencheur =====
CREATE TABLE ca_jour_categorie_tr (
  jour date NOT NULL, categorie_id int NOT NULL, ca numeric NOT NULL,
  PRIMARY KEY (jour, categorie_id));
-- Écritures de référence, sans déclencheur : 20 000 commandes d'une ligne
CREATE OR REPLACE FUNCTION ecrire(debut bigint) RETURNS void LANGUAGE sql AS $$
  INSERT INTO commande SELECT g, 1 + (g % 49999)::int, now() FROM generate_series(debut, debut + 19999) g;
  INSERT INTO ligne_commande SELECT g, 1, 1 + (g % 1999)::int, 1, 10 FROM generate_series(debut, debut + 19999) g;
$$;
INSERT INTO mesure (variante, operation, duree_ms)
  SELECT 'A. normalisé', 'écriture de 20 000 lignes', chrono('SELECT ecrire(1000001)', 1);

-- La table de synthèse part d'un calcul complet, fait juste avant de poser le déclencheur
INSERT INTO ca_jour_categorie_tr
  SELECT co.passee_le::date, p.categorie_id, sum(l.quantite * l.prix_unitaire)
  FROM ligne_commande l
  JOIN commande co ON co.id = l.commande_id
  JOIN produit p   ON p.id = l.produit_id
  GROUP BY 1, 2;

CREATE OR REPLACE FUNCTION maj_ca_jour_categorie() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  INSERT INTO ca_jour_categorie_tr (jour, categorie_id, ca)
  SELECT co.passee_le::date, p.categorie_id, NEW.quantite * NEW.prix_unitaire
  FROM commande co, produit p
  WHERE co.id = NEW.commande_id AND p.id = NEW.produit_id
  ON CONFLICT (jour, categorie_id) DO UPDATE SET ca = ca_jour_categorie_tr.ca + excluded.ca;
  RETURN NULL;
END $$;
CREATE TRIGGER ligne_commande_ca AFTER INSERT ON ligne_commande
  FOR EACH ROW EXECUTE FUNCTION maj_ca_jour_categorie();

INSERT INTO mesure (variante, operation, duree_ms)
  SELECT 'C. déclencheur', 'écriture de 20 000 lignes', chrono('SELECT ecrire(2000001)', 1);
ANALYZE ca_jour_categorie_tr;

INSERT INTO mesure (variante, operation, duree_ms) SELECT 'C. déclencheur', 'lecture du tableau de bord', chrono($q$
  SELECT c.nom, sum(t.ca)
  FROM ca_jour_categorie_tr t JOIN categorie c ON c.id = t.categorie_id
  WHERE t.jour >= (now() - interval '30 days')::date
  GROUP BY c.nom
$q$);

-- Cohérence : les trois variantes donnent-elles le même total ?
\echo 'Totaux sur 30 jours, après les 40 000 écritures, avant de rafraîchir la vue :'
SELECT
  (SELECT sum(l.quantite * l.prix_unitaire) FROM ligne_commande l
     JOIN commande co ON co.id = l.commande_id
    WHERE co.passee_le >= date_trunc('day', now() - interval '30 days'))      AS total_normalise,
  (SELECT sum(ca) FROM ca_jour_categorie
    WHERE jour >= date_trunc('day', now() - interval '30 days'))             AS total_vue_materialisee,
  (SELECT sum(ca) FROM ca_jour_categorie_tr
    WHERE jour >= date_trunc('day', now() - interval '30 days')::date)        AS total_declencheur;

REFRESH MATERIALIZED VIEW ca_jour_categorie;
\echo 'Après REFRESH MATERIALIZED VIEW :'
SELECT (SELECT sum(ca) FROM ca_jour_categorie
         WHERE jour >= date_trunc('day', now() - interval '30 days')) AS total_vue_materialisee;

\echo
SELECT variante, operation, duree_ms AS "durée (ms)" FROM mesure ORDER BY ordre;
SELECT
  (SELECT count(*) FROM ligne_commande)        AS lignes_de_commande,
  (SELECT count(*) FROM ca_jour_categorie)     AS lignes_vue_materialisee,
  pg_size_pretty(pg_total_relation_size('ligne_commande')) AS taille_lignes,
  pg_size_pretty(pg_total_relation_size('ca_jour_categorie')) AS taille_vue;
