-- Schéma de la démonstration du chapitre III.2 : un schéma par service.
-- Chaque service n'écrit que dans le sien ; en production, ce seraient
-- quatre bases. Le schéma saga garde l'état des sagas de l'orchestrateur.

CREATE SCHEMA commande;
CREATE TABLE commande.commande (
  id        text PRIMARY KEY,
  client    text NOT NULL,
  produit   text NOT NULL,
  quantite  int  NOT NULL,
  statut    text NOT NULL   -- EN_ATTENTE, CONFIRMEE, ANNULEE
);

CREATE SCHEMA stock;
CREATE TABLE stock.article (
  produit     text PRIMARY KEY,
  disponible  int  NOT NULL CHECK (disponible >= 0)
);
CREATE TABLE stock.reservation (
  cle       text    PRIMARY KEY,   -- identifiant de la saga : clé d'idempotence
  produit   text    NOT NULL,
  quantite  int     NOT NULL,
  liberee   boolean NOT NULL DEFAULT false
);
INSERT INTO stock.article VALUES ('clavier', 5), ('casque', 10), ('ecran', 0), ('souris', 1);

CREATE SCHEMA paiement;
CREATE TABLE paiement.operation (
  n                 bigserial PRIMARY KEY,
  cle               text UNIQUE NOT NULL,   -- saga/debit, saga/remboursement
  commande          text NOT NULL,
  type              text NOT NULL,          -- DEBIT, REMBOURSEMENT
  montant_centimes  int  NOT NULL
);

CREATE SCHEMA livraison;
CREATE TABLE livraison.creneau (
  cle       text PRIMARY KEY,
  commande  text NOT NULL
);

CREATE SCHEMA saga;
CREATE TABLE saga.saga (
  id                text PRIMARY KEY,
  client            text NOT NULL,
  produit           text NOT NULL,
  quantite          int  NOT NULL,
  montant_centimes  int  NOT NULL,
  carte             text NOT NULL,
  adresse           text NOT NULL,
  etape             int  NOT NULL,   -- prochaine étape à faire, ou à compenser
  statut            text NOT NULL    -- EN_COURS, COMPENSATION, TERMINEE, ANNULEE
);
