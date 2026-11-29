-- NOT VALID : la contrainte s'applique aux nouvelles lignes tout de suite,
-- sans relire le million de lignes existantes sous un verrou exclusif.
ALTER TABLE commande ADD CONSTRAINT commande_montant_check CHECK (montant >= 0) NOT VALID;
