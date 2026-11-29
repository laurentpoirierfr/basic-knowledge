-- Schéma de la démonstration du chapitre III.5 : un catalogue de 1 000
-- produits, la source de vérité que le cache recopie.

CREATE TABLE produit (
  id             int  PRIMARY KEY,
  libelle        text NOT NULL,
  prix_centimes  int  NOT NULL,
  version        int  NOT NULL DEFAULT 1   -- augmente à chaque modification
);

INSERT INTO produit (id, libelle, prix_centimes)
SELECT g, 'Produit ' || g, 990 + (g * 37) % 9000
FROM generate_series(1, 1000) AS g;

-- Le produit 1 sert aux scénarios de mise à jour.
UPDATE produit SET libelle = 'Moulin à café', prix_centimes = 4990 WHERE id = 1;
