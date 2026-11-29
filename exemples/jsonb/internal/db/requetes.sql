-- name: CreerProduit :exec
INSERT INTO produit (id, data) VALUES (@id, @data);

-- name: Produit :one
SELECT id, data FROM produit WHERE id = @id;

-- Égalité sur une propriété, tri sur une autre : index produit_categorie_prix.
-- name: ProduitsDeCategorie :many
SELECT id, data FROM produit
WHERE data->>'categorie' = @categorie::text
ORDER BY (data->>'prix_centimes')::int
LIMIT @limite;

-- Contenance : le document contient-il ce fragment ? Index GIN produit_data.
-- name: ProduitsContenant :many
SELECT id, (data->>'libelle')::text AS libelle
FROM produit
WHERE data @> @fragment::jsonb
ORDER BY id
LIMIT 20;

-- Chemin SQL/JSON : une condition sur une valeur du document. Le GIN produit_data ne
-- sert que les égalités (== constante) ; une comparaison (>) parcourt la table.
-- name: ProduitsSelonChemin :many
SELECT id, (data->>'libelle')::text AS libelle
FROM produit
WHERE data @@ @condition::jsonpath
ORDER BY id
LIMIT 20;

-- Un intervalle sur une propriété numérique : index d'expression produit_puissance.
-- name: ProduitsPlusPuissantsQue :many
SELECT id, (data->>'libelle')::text AS libelle,
       (data->'caracteristiques'->>'puissance_w')::int AS puissance_w
FROM produit
WHERE (data->'caracteristiques'->>'puissance_w')::int > @watts::int
ORDER BY puissance_w DESC
LIMIT 20;

-- Modifier une seule propriété, sans réécrire le document côté application.
-- name: ModifierPrix :execrows
UPDATE produit
SET data = jsonb_set(data, '{prix_centimes}', to_jsonb(@prix_centimes::int))
WHERE id = @id;

-- Ajouter une étiquette si elle n'y est pas déjà : rejouer ne change rien.
-- name: AjouterEtiquette :execrows
UPDATE produit
SET data = jsonb_set(data, '{etiquettes}',
                     coalesce(data->'etiquettes', '[]'::jsonb) || to_jsonb(@etiquette::text))
WHERE id = @id
  AND NOT data @> jsonb_build_object('etiquettes', jsonb_build_array(@etiquette::text));

-- name: StatistiquesParCategorie :many
SELECT (data->>'categorie')::text                AS categorie,
       count(*)                                  AS produits,
       min((data->>'prix_centimes')::int)::int   AS prix_min,
       max((data->>'prix_centimes')::int)::int   AS prix_max
FROM produit
GROUP BY 1
ORDER BY 1;
