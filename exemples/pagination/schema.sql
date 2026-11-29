-- Schéma de la démonstration du chapitre II.7 : un million de commandes, une
-- toutes les 30 secondes depuis le 1er janvier 2026, réparties entre 5 000
-- clients (200 commandes chacun).

CREATE TABLE commande (
  id              bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  client          text        NOT NULL,
  statut          text        NOT NULL,
  total_centimes  int         NOT NULL,
  cree_le         timestamptz NOT NULL
);

INSERT INTO commande (client, statut, total_centimes, cree_le)
SELECT 'client-' || (g % 5000),
       (ARRAY['PAYEE', 'EXPEDIEE', 'LIVREE'])[g % 3 + 1],
       990 + (g * 37) % 20000,
       timestamptz '2026-01-01 00:00:00+00' + g * interval '30 seconds'
FROM generate_series(1, 1000000) AS g;

-- L'index du tri « les plus récentes d'abord », départagé par l'identifiant.
CREATE INDEX commande_cree_le_idx ON commande (cree_le DESC, id DESC);

ANALYZE commande;
