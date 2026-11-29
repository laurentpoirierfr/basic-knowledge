-- Un produit : un identifiant, et toutes ses données dans un document jsonb.
CREATE TABLE produit (
  id    text  PRIMARY KEY,
  data  jsonb NOT NULL,
  -- Le document est libre, sauf ce que toute l'application suppose.
  CONSTRAINT produit_data_valide CHECK (
    jsonb_typeof(data) = 'object'
    -- Les clés d'abord : une clé absente donnerait NULL ci-dessous, et un CHECK
    -- qui vaut NULL laisse passer la ligne. ?& renvoie false, jamais NULL.
    AND data ?& ARRAY['libelle', 'categorie', 'prix_centimes']
    AND jsonb_typeof(data->'libelle') = 'string'
    AND jsonb_typeof(data->'categorie') = 'string'
    AND jsonb_typeof(data->'prix_centimes') = 'number'
    -- Une structure Go encode ses champs vides en "" et 0 : les refuser aussi.
    AND data->>'libelle' <> '' AND data->>'categorie' <> ''
    AND (data->>'prix_centimes')::int > 0)
);

-- Recherches par contenance (@>) et par chemin SQL/JSON (@@, @?) dans tout le document.
CREATE INDEX produit_data ON produit USING gin (data jsonb_path_ops);

-- Une catégorie, triée par prix : un index B-tree sur deux propriétés extraites.
CREATE INDEX produit_categorie_prix
  ON produit ((data->>'categorie'), ((data->>'prix_centimes')::int));

-- Un intervalle sur une propriété numérique : le GIN ne sert pas les comparaisons
-- (>, <), un B-tree sur l'expression, si.
CREATE INDEX produit_puissance
  ON produit (((data->'caracteristiques'->>'puissance_w')::int));

-- Un code EAN unique, quand il est présent.
CREATE UNIQUE INDEX produit_ean ON produit ((data->>'ean')) WHERE data ? 'ean';
