-- Schéma de la démonstration du chapitre III.1, créé sur le primaire ;
-- le réplica le reçoit par la réplication.
CREATE TABLE commande (
  id      text PRIMARY KEY,
  statut  text NOT NULL
);
