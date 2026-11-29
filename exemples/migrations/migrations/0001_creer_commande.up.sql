-- La table des commandes, et un million de lignes pour que les migrations
-- suivantes prennent un temps mesurable.
CREATE TABLE commande (
  id       bigint        GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  client   text          NOT NULL,
  montant  numeric(10,2) NOT NULL,   -- en euros ; sera remplacé par total_centimes
  statut   text          NOT NULL,
  cree_le  timestamptz   NOT NULL DEFAULT now()
);

INSERT INTO commande (client, montant, statut)
SELECT 'client-' || (g % 50000), (g % 20000) / 100.0, (ARRAY['PAYEE', 'EXPEDIEE', 'LIVREE'])[g % 3 + 1]
FROM generate_series(1, 1000000) AS g;
