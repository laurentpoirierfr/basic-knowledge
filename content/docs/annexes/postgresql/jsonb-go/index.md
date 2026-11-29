---
title: "A.6 Le jsonb en Go avec sqlc"
weight: 6
---

# A.6 Le `jsonb` en Go avec sqlc

[sqlc](https://sqlc.dev) part de l'autre bout que les ORM : on écrit le SQL, et sqlc génère le code Go qui l'exécute, avec des types. Les requêtes de la [page A.5](../jsonb/) restent du SQL lisible, et le compilateur Go vérifie les paramètres et les résultats. Le programme complet est dans [`exemples/jsonb`](https://github.com/laurentpoirierfr/basic-knowledge/tree/main/exemples/jsonb).

```
exemples/jsonb/
  sqlc.yaml                     configuration de sqlc
  internal/db/schema.sql        le schéma de la page A.5
  internal/db/requetes.sql      les requêtes, annotées
  internal/db/*.gen.go          le code généré, à ne pas modifier
  internal/catalogue/           le type Go du document
  main.go                       le programme de démonstration
  generer.sh, demo.sh           régénérer le code, lancer la démonstration
```

## Le document en structure Go

Le document `data` correspond à une structure Go, avec ses balises JSON :

```go
// Donnees est le contenu de la colonne produit.data. pgx la convertit en JSON
// à l'écriture et la décode à la lecture : la base ne voit qu'un document.
type Donnees struct {
	Libelle          string         `json:"libelle"`
	Categorie        string         `json:"categorie"`
	PrixCentimes     int            `json:"prix_centimes"`
	EAN              string         `json:"ean,omitempty"`
	Etiquettes       []string       `json:"etiquettes,omitempty"`
	Caracteristiques map[string]any `json:"caracteristiques,omitempty"`
}
```

Les propriétés connues de toute l'application sont des champs typés ; ce qui varie d'un produit à l'autre reste une table d'association (`map[string]any`).

## La configuration

```yaml
version: "2"
sql:
  - engine: "postgresql"
    schema: "internal/db/schema.sql"
    queries: "internal/db/requetes.sql"
    gen:
      go:
        package: "db"
        out: "internal/db"
        sql_package: "pgx/v5"
        emit_json_tags: true
        emit_empty_slices: true
        overrides:
          # sqlc ne connaît pas jsonpath : une condition SQL/JSON est une chaîne.
          - db_type: "jsonpath"
            go_type: "string"
          # La colonne data est lue et écrite comme une structure Go :
          # pgx la convertit en JSON dans les deux sens.
          - column: "produit.data"
            go_type:
              import: "github.com/laurentpoirierfr/basic-knowledge/exemples/jsonb/internal/catalogue"
              type: "Donnees"
        output_db_file_name: "db.gen.go"
        output_models_file_name: "modeles.gen.go"
        output_files_suffix: ".gen"
```

Sans la surcharge de `produit.data`, sqlc génère un `[]byte` : le JSON brut, à décoder à la main. Avec elle, le modèle généré porte directement la structure :

```go
type Produit struct {
	ID   string            `json:"id"`
	Data catalogue.Donnees `json:"data"`
}
```

## Les requêtes annotées

Chaque requête porte un nom et la forme de son résultat : `:one` (une ligne), `:many` (une tranche), `:exec` (rien), `:execrows` (le nombre de lignes modifiées). Les paramètres s'écrivent `@nom`, et leur type se fixe par un transtypage.

```sql
-- name: ProduitsDeCategorie :many
SELECT id, data FROM produit
WHERE data->>'categorie' = @categorie::text
ORDER BY (data->>'prix_centimes')::int
LIMIT @limite;

-- name: ProduitsContenant :many
SELECT id, (data->>'libelle')::text AS libelle
FROM produit
WHERE data @> @fragment::jsonb
ORDER BY id
LIMIT 20;

-- name: ProduitsPlusPuissantsQue :many
SELECT id, (data->>'libelle')::text AS libelle,
       (data->'caracteristiques'->>'puissance_w')::int AS puissance_w
FROM produit
WHERE (data->'caracteristiques'->>'puissance_w')::int > @watts::int
ORDER BY puissance_w DESC
LIMIT 20;

-- name: AjouterEtiquette :execrows
UPDATE produit
SET data = jsonb_set(data, '{etiquettes}',
                     coalesce(data->'etiquettes', '[]'::jsonb) || to_jsonb(@etiquette::text))
WHERE id = @id
  AND NOT data @> jsonb_build_object('etiquettes', jsonb_build_array(@etiquette::text));
```

sqlc en tire des méthodes typées :

```go
func (q *Queries) Produit(ctx context.Context, id string) (Produit, error)
func (q *Queries) ProduitsDeCategorie(ctx context.Context, arg ProduitsDeCategorieParams) ([]Produit, error)
func (q *Queries) ProduitsContenant(ctx context.Context, fragment []byte) ([]ProduitsContenantRow, error)
func (q *Queries) ProduitsSelonChemin(ctx context.Context, condition string) ([]ProduitsSelonCheminRow, error)
func (q *Queries) ProduitsPlusPuissantsQue(ctx context.Context, watts int32) ([]ProduitsPlusPuissantsQueRow, error)
func (q *Queries) ModifierPrix(ctx context.Context, arg ModifierPrixParams) (int64, error)
func (q *Queries) AjouterEtiquette(ctx context.Context, arg AjouterEtiquetteParams) (int64, error)
```

> [!WARNING]
> **Transtyper chaque expression extraite.** Sans `::text` ou `::int`, sqlc ne sait pas quel type renvoie `data->>'libelle'`, et génère un `interface{}`. Le transtypage donne un `string` ou un `int32`, et documente la requête du même coup.

## L'utilisation

```go
q := db.New(pool)

// Écrire : data est une structure, pgx l'encode en JSON.
err := q.CreerProduit(ctx, db.CreerProduitParams{ID: "p-moulin-electrique", Data: catalogue.Donnees{
	Libelle: "Moulin à café électrique", Categorie: "moulins", PrixCentimes: 12900, EAN: "3700000000024",
	Caracteristiques: map[string]any{"meule": "acier", "electrique": true, "puissance_w": 150}}})

// Lire : data arrive décodé.
p, err := q.Produit(ctx, "p-moulin-electrique")
fmt.Println(p.Data.Libelle, p.Data.PrixCentimes)

// Filtrer par contenance : le fragment est du JSON.
fragment, _ := json.Marshal(map[string]any{"caracteristiques": map[string]any{"meule": "céramique"}})
contenant, err := q.ProduitsContenant(ctx, fragment)

// Filtrer par intervalle : un paramètre typé.
forts, err := q.ProduitsPlusPuissantsQue(ctx, 140)

// Une violation de contrainte se reconnaît à son nom.
if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
	fmt.Println(pgErr.ConstraintName) // produit_ean, produit_data_valide
}
```

La sortie du programme, extraite de [`resultats.txt`](https://github.com/laurentpoirierfr/basic-knowledge/blob/main/exemples/jsonb/resultats.txt) :

```text
=== 1. Lire un produit : data arrive décodé dans une structure Go
p-moulin-electrique : Moulin à café électrique, 12900 centimes,
  caractéristiques map[electrique:true meule:acier puissance_w:150]

=== 5. Intervalle sur une propriété : index d'expression
p-moulin-electrique : Moulin à café électrique, 150 W

=== 6. Modifier une propriété, ajouter une étiquette deux fois
ModifierPrix : 1 ligne modifiée
AjouterEtiquette(promo) : 1 ligne modifiée
AjouterEtiquette(promo) : 0 ligne modifiée
p-moulin-manuel : 3490 centimes, étiquettes [promo]

=== 8. Agréger sur des propriétés
accessoires   40000 produits, de   103 à 20098 centimes
cafetieres    40001 produits, de   102 à 20097 centimes
filtres       40001 produits, de   104 à 20099 centimes
moulins       40002 produits, de   100 à 20095 centimes
tasses        40000 produits, de   101 à 20096 centimes
```

## Les pièges rencontrés

- **Les valeurs vides de Go passent les contraintes de type.** Un produit créé sans catégorie s'encode en `"categorie": ""`, une chaîne, et sans prix en `"prix_centimes": 0`, un nombre. Une contrainte qui ne vérifie que les types les accepte. Celle de la page A.5 refuse aussi les chaînes vides, les prix nuls et les clés absentes (avec `?&`, car une clé absente rendrait la condition `NULL`, et une contrainte qui vaut `NULL` laisse passer la ligne).
- **Les nombres d'un `map[string]any` reviennent en `float64`.** `encoding/json` décode tout nombre sans type précis en `float64` : `puissance_w` s'affiche `150`, mais c'est un `float64`, pas un `int`. Pour un montant, on garde un champ typé (`PrixCentimes int`), jamais une valeur de la table d'association ([chapitre I.7](../../../donnees/temps-argent/argent/)).
- **`jsonpath` n'est pas connu de sqlc** : sans la surcharge, le paramètre est un `interface{}`.
- **Un chemin SQL/JSON avec `>` ne profite pas de l'index GIN** ([page A.5](../jsonb/)) : pour un intervalle, une requête dédiée sur une expression indexée, comme `ProduitsPlusPuissantsQue`.

## Régénérer et lancer

```bash
cd exemples/jsonb
./generer.sh     # sqlc 1.31.1, dans son image officielle (docker ou podman)
./demo.sh        # PostgreSQL 18 dans un conteneur, puis go run .
```

Le code généré est versionné : on peut lire et lancer l'exemple sans installer sqlc. On ne le modifie jamais à la main ; on change `schema.sql` ou `requetes.sql`, puis on régénère.
