-- Contracter : l'ancienne colonne disparaît, une fois qu'aucune version de
-- l'application ne la lit ni ne l'écrit.
SET lock_timeout = '100ms';
ALTER TABLE commande DROP COLUMN montant;
