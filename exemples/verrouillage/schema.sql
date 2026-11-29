-- Schéma de la démonstration du chapitre I.4 : une fiche produit, avec sa
-- version (verrouillage optimiste) et son bail (verrouillage pessimiste).
DROP TABLE IF EXISTS produit;
CREATE TABLE produit (
  id             bigint PRIMARY KEY,
  libelle        text          NOT NULL,
  description    text          NOT NULL,
  prix           numeric(10,2) NOT NULL,
  version        bigint        NOT NULL DEFAULT 1,   -- verrouillage optimiste
  verrou_par     text,                               -- verrouillage pessimiste
  verrou_expire  timestamptz
);
INSERT INTO produit (id, libelle, description, prix)
VALUES (1, 'Moulin à café manuel', 'Meules coniques en céramique.', 39.90);
