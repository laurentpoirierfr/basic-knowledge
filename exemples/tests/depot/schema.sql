-- Schéma du dépôt de commandes de la démonstration du chapitre III.9.
-- Ses contraintes sont celles que le faux en mémoire doit reproduire.

CREATE TABLE commande (
  id              text PRIMARY KEY,                           -- un rejeu est refusé
  client          text NOT NULL,
  total_centimes  int  NOT NULL CHECK (total_centimes >= 0)   -- pas de total négatif
);
