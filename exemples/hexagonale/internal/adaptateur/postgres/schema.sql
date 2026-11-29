-- Les tables de l'adaptateur PostgreSQL : seul ce paquet les connaît.

CREATE TABLE produit (
  code           text PRIMARY KEY,
  prix_centimes  int  NOT NULL
);

CREATE TABLE commande (
  id                   text        PRIMARY KEY,
  client               text        NOT NULL,
  frais_port_centimes  int         NOT NULL,
  total_centimes       int         NOT NULL,
  passee_le            timestamptz NOT NULL
);

CREATE TABLE ligne_commande (
  commande_id    text NOT NULL REFERENCES commande,
  numero         int  NOT NULL,
  produit        text NOT NULL,
  quantite       int  NOT NULL,
  prix_centimes  int  NOT NULL,
  PRIMARY KEY (commande_id, numero)
);
