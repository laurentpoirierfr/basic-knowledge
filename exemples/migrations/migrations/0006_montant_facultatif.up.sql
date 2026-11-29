-- Transition : l'ancienne colonne devient facultative, pour que la version
-- de l'application qui ne l'écrit plus puisse insérer.
SET lock_timeout = '100ms';
ALTER TABLE commande ALTER COLUMN montant DROP NOT NULL;
