-- VALIDATE relit les lignes existantes, sous un verrou qui laisse passer
-- lectures et écritures. Dans une migration à part : dans la même que le
-- NOT VALID, les deux partageraient une transaction et son verrou exclusif.
ALTER TABLE commande VALIDATE CONSTRAINT commande_montant_check;
