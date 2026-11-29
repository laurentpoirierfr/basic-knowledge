-- Schéma de la démonstration du chapitre II.2 : la table commande, la table
-- outbox (evenement_sortant) et, côté consommateur, la déduplication.
DROP TABLE IF EXISTS commande, evenement_sortant, message_traite, email_confirmation;

CREATE TABLE commande (
  id       bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  montant  numeric(10,2) NOT NULL
);

CREATE TABLE evenement_sortant (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),  -- ordonné dans le temps (chapitre I.2)
  agregat_id  bigint      NOT NULL,               -- la commande concernée
  type        text        NOT NULL,               -- CommandePayee
  charge      jsonb       NOT NULL,               -- le contenu du message
  cree_le     timestamptz NOT NULL DEFAULT now(),
  publie_le   timestamptz                         -- NULL tant qu'il n'est pas publié
);

-- Index partiel : il ne contient que les événements en attente, et reste minuscule
CREATE INDEX evenement_sortant_en_attente ON evenement_sortant (id) WHERE publie_le IS NULL;

-- Côté consommateur
CREATE TABLE message_traite (message_id text PRIMARY KEY);
CREATE TABLE email_confirmation (commande_id bigint NOT NULL);
