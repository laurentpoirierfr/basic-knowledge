-- CONCURRENTLY : l'index se construit sans bloquer les écritures. Il ne peut
-- pas s'exécuter dans une transaction : la migration ne contient donc que
-- cette instruction.
CREATE INDEX CONCURRENTLY commande_client_idx ON commande (client);
