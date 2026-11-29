-- Schéma de la démonstration du chapitre III.6 : la sécurité au niveau des
-- lignes (RLS), en défense en profondeur. L'application se connecte avec le
-- rôle app, et ne voit que les commandes du client déclaré pour la transaction.

CREATE ROLE app LOGIN PASSWORD 'demo';

CREATE TABLE commande (
  id              text PRIMARY KEY,
  client          text NOT NULL,
  total_centimes  int  NOT NULL
);
INSERT INTO commande VALUES ('c1', 'ana', 4990), ('c2', 'bob', 12900), ('c3', 'ana', 1990);

GRANT SELECT ON commande TO app;

ALTER TABLE commande ENABLE ROW LEVEL SECURITY;

-- Une ligne n'est visible que si son client est celui de la transaction.
-- Sans client déclaré, current_setting renvoie NULL : aucune ligne.
CREATE POLICY commande_du_client ON commande
  FOR SELECT TO app
  USING (client = current_setting('app.client', true));
