-- Schéma de la démonstration du chapitre III.4 : un monolithe modulaire dans
-- une seule base PostgreSQL. Chaque module a son schéma et son rôle ; il
-- possède ses tables, et les autres modules n'y accèdent que par son API
-- publique, ici une fonction.

CREATE ROLE module_stock    LOGIN PASSWORD 'demo';
CREATE ROLE module_commande LOGIN PASSWORD 'demo';

CREATE SCHEMA stock    AUTHORIZATION module_stock;
CREATE SCHEMA commande AUTHORIZATION module_commande;

-- Le module stock crée ses tables et son API, sous son propre rôle.
SET ROLE module_stock;

CREATE TABLE stock.article (
  produit     text PRIMARY KEY,
  disponible  int  NOT NULL,
  entrepot    text NOT NULL   -- un détail interne au module stock
);
INSERT INTO stock.article VALUES ('casque', 7, 'Lyon'), ('souris', 0, 'Lille');

-- API publique du module stock : ce que les autres ont le droit de savoir.
CREATE FUNCTION stock.disponible(p_produit text) RETURNS int
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = stock
  AS $$ SELECT disponible FROM stock.article WHERE produit = p_produit $$;
REVOKE ALL ON FUNCTION stock.disponible(text) FROM PUBLIC;

RESET ROLE;

-- Le module commande peut appeler l'API du stock, et rien d'autre.
GRANT USAGE ON SCHEMA stock TO module_commande;
GRANT EXECUTE ON FUNCTION stock.disponible(text) TO module_commande;

-- Le module commande crée ses tables, sous son propre rôle.
SET ROLE module_commande;

CREATE TABLE commande.ligne (
  commande  text NOT NULL,
  produit   text NOT NULL,   -- une référence au produit, pas une clé étrangère
  quantite  int  NOT NULL,
  PRIMARY KEY (commande, produit)
);
INSERT INTO commande.ligne VALUES ('c1', 'casque', 1);

RESET ROLE;
