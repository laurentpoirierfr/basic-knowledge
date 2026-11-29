---
title: "A.5 Le jsonb en pratique"
weight: 5
---

# A.5 Le `jsonb` en pratique

La [page A.2](../relationnel-document/) a posé le principe : un cœur relationnel, et du `jsonb` pour ce qui varie. Cette page va jusqu'au bout du modèle document : une table qui ne contient qu'un identifiant et un document, des index construits sur les propriétés du document, et les requêtes qui les utilisent. La [page suivante](../jsonb-go/) en tire du code Go avec sqlc.

## La table : un identifiant et un document

```sql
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
```

Un document de cette table :

```json
{
  "libelle": "Moulin à café électrique",
  "categorie": "moulins",
  "prix_centimes": 12900,
  "ean": "3700000000024",
  "caracteristiques": {"meule": "acier", "electrique": true, "puissance_w": 150}
}
```

> [!WARNING]
> Une contrainte `CHECK` ne refuse une ligne que si elle vaut `false`. Si une clé manque, `jsonb_typeof(data->'categorie')` vaut `NULL`, toute la condition vaut `NULL`, et le document **passe**. La première version de cette contrainte avait ce défaut : la démonstration l'a révélé. On teste donc la présence des clés avec `?&`, qui renvoie `false` et jamais `NULL`.

Ce modèle convient à un catalogue dont les fiches varient beaucoup, à des données reçues d'un système externe, ou à un prototype dont le schéma bouge encore. Il garde les garanties de PostgreSQL : transactions, contraintes, index. La contrainte `CHECK` fixe le minimum que toute l'application suppose ; le reste du document est libre. Le prix est en centimes entiers, comme le recommande le [chapitre I.7](../../../donnees/temps-argent/argent/).

## Lire dans un document

| Opérateur | Renvoie | Exemple | Résultat |
|---|---|---|---|
| `->` | du `jsonb` | `data->'caracteristiques'` | `{"meule": "acier", …}` |
| `->>` | du `text` | `data->>'categorie'` | `moulins` |
| `#>>` | du `text`, par chemin | `data #>> '{caracteristiques,meule}'` | `acier` |
| `@>` | un booléen : contient ce fragment ? | `data @> '{"categorie": "moulins"}'` | `true` |
| `?` | un booléen : cette clé existe ? | `data ? 'ean'` | `true` |
| `@@` | un booléen : ce chemin SQL/JSON est vrai ? | `data @@ '$.prix_centimes > 10000'` | `true` |

`->>` renvoie toujours du texte : pour comparer un nombre, on convertit, `(data->>'prix_centimes')::int`. Comparer le texte `'900'` à `'12900'` donnerait l'ordre alphabétique, pas l'ordre numérique.

## Indexer les propriétés du document

Chaque forme de requête a son index :

```sql
-- Contenance (@>) et chemins SQL/JSON avec égalité (@@, @?) dans tout le document.
CREATE INDEX produit_data ON produit USING gin (data jsonb_path_ops);

-- Une catégorie, triée par prix : un B-tree sur deux propriétés extraites.
CREATE INDEX produit_categorie_prix
  ON produit ((data->>'categorie'), ((data->>'prix_centimes')::int));

-- Un intervalle sur une propriété numérique.
CREATE INDEX produit_puissance
  ON produit (((data->'caracteristiques'->>'puissance_w')::int));

-- Un code EAN unique, quand il est présent.
CREATE UNIQUE INDEX produit_ean ON produit ((data->>'ean')) WHERE data ? 'ean';
```

| Index | Sert | Ne sert pas |
|---|---|---|
| GIN `jsonb_path_ops` sur `data` | `@>` ; `@@` et `@?` avec des égalités (`== constante`) | `?` ; les comparaisons `>`, `<` ; le tri |
| GIN `jsonb_ops` (par défaut) sur `data` | les mêmes, plus `?`, `?|`, `?&` | les comparaisons ; le tri. Il est plus gros que `jsonb_path_ops` |
| B-tree sur une expression | l'égalité, l'intervalle et le tri sur cette propriété | les autres propriétés |
| B-tree `UNIQUE` sur une expression | l'unicité d'une propriété, éventuellement partielle | |

Les index d'expression suivent les règles du [chapitre I.8](../../../donnees/index/usages/) : la requête doit écrire **exactement** la même expression, et l'ordre des colonnes d'un index composite compte. Ils ont un avantage de plus : PostgreSQL calcule des statistiques sur l'expression indexée, ce qu'il ne fait pas pour l'intérieur d'un document.

## Consulter avec des filtres

Le programme de démonstration charge 200 004 produits, puis exécute chaque requête et affiche son plan.

**Égalité et tri** : les trois moulins les moins chers, par l'index `produit_categorie_prix`.

```sql
SELECT id, data FROM produit
WHERE data->>'categorie' = 'moulins'
ORDER BY (data->>'prix_centimes')::int
LIMIT 3;
```

```text
    Limit
      ->  Index Scan using produit_categorie_prix on produit
            Index Cond: ((data ->> 'categorie'::text) = 'moulins'::text)
```

**Contenance** : les produits à meule céramique, à n'importe quelle profondeur du document, par l'index GIN.

```sql
SELECT id, data->>'libelle' FROM produit
WHERE data @> '{"caracteristiques": {"meule": "céramique"}}';
```

```text
p-moulin-manuel : Moulin à café manuel
    Bitmap Heap Scan on produit
      Recheck Cond: (data @> '{"caracteristiques": {"meule": "céramique"}}'::jsonb)
      ->  Bitmap Index Scan on produit_data
            Index Cond: (data @> '{"caracteristiques": {"meule": "céramique"}}'::jsonb)
```

**Chemin SQL/JSON** : le piège. Une condition d'égalité utilise l'index GIN ; une comparaison, non.

```sql
SELECT id FROM produit WHERE data @@ '$.caracteristiques.meule == "céramique"';  -- index GIN
SELECT id FROM produit WHERE data @@ '$.caracteristiques.puissance_w > 140';     -- toute la table
```

```text
--- plan :
    Gather
      Workers Planned: 2
      ->  Parallel Seq Scan on produit
            Filter: (data @@ '($."caracteristiques"."puissance_w" > 140)'::jsonpath)
--- plan, un chemin avec une égalité (== constante) :
    Bitmap Heap Scan on produit
      Recheck Cond: (data @@ '($."caracteristiques"."meule" == "céramique")'::jsonpath)
      ->  Bitmap Index Scan on produit_data
            Index Cond: (data @@ '($."caracteristiques"."meule" == "céramique")'::jsonpath)
```

**Intervalle sur une propriété** : un index d'expression B-tree, et la condition écrite avec la même expression.

```sql
SELECT id, data->>'libelle' FROM produit
WHERE (data->'caracteristiques'->>'puissance_w')::int > 140;
```

```text
p-moulin-electrique : Moulin à café électrique, 150 W
    Index Scan using produit_puissance on produit
      Index Cond: ((((data -> 'caracteristiques'::text) ->> 'puissance_w'::text))::integer > 140)
```

**Agréger** : sur une propriété, comme sur une colonne.

```sql
SELECT data->>'categorie' AS categorie, count(*) AS produits,
       min((data->>'prix_centimes')::int) AS prix_min,
       max((data->>'prix_centimes')::int) AS prix_max
FROM produit GROUP BY 1 ORDER BY 1;
```

## Modifier une partie du document

PostgreSQL modifie un document sans que l'application le relise et le réécrive :

| Opération | Expression |
|---|---|
| Remplacer une propriété | `jsonb_set(data, '{prix_centimes}', '3490')` |
| Fusionner des propriétés | `data \|\| '{"stock": 12, "actif": true}'` |
| Retirer une propriété | `data - 'ean'` |
| Retirer une propriété imbriquée | `data #- '{caracteristiques,couleur}'` |
| Ajouter à un tableau | `jsonb_set(data, '{etiquettes}', coalesce(data->'etiquettes', '[]') \|\| '"promo"')` |

Ajouter une étiquette seulement si elle n'y est pas déjà rend l'opération idempotente, comme au [chapitre II.1](../../../echanges/idempotence/cle/) : la rejouer ne change rien.

```sql
UPDATE produit
SET data = jsonb_set(data, '{etiquettes}',
                     coalesce(data->'etiquettes', '[]'::jsonb) || to_jsonb('promo'::text))
WHERE id = 'p-moulin-manuel'
  AND NOT data @> '{"etiquettes": ["promo"]}';
```

```text
AjouterEtiquette(promo) : 1 ligne modifiée
AjouterEtiquette(promo) : 0 ligne modifiée
```

Ces opérations restent soumises à la limite vue en [page A.2](../relationnel-document/) : PostgreSQL réécrit toute la ligne, même pour changer une seule propriété.

## Les contraintes sur le document

```text
=== 7. Contraintes : un EAN déjà pris, un produit sans catégorie
même EAN, refusé : produit_ean (23505)
un produit sans catégorie, refusé : produit_data_valide
un document sans la clé categorie, refusé : produit_data_valide
```

Le document est libre, mais pas sans règles : la base refuse un EAN en double, une catégorie vide et une clé manquante, quel que soit le programme qui écrit.

La [page suivante](../jsonb-go/) montre le programme Go qui a produit ces résultats, avec le code généré par sqlc.
