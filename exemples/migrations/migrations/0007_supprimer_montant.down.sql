-- La colonne revient, mais ses valeurs sont perdues : on les recalcule.
ALTER TABLE commande ADD COLUMN montant numeric(10,2);
UPDATE commande SET montant = total_centimes / 100.0;
