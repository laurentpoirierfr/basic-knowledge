-- Étendre : la nouvelle colonne, facultative, sans valeur par défaut. L'ajout
-- est instantané, mais demande un instant le verrou exclusif de la table :
-- on n'attend pas plus de 100 ms pour l'obtenir.
SET lock_timeout = '100ms';
ALTER TABLE commande ADD COLUMN total_centimes int;
