// Démonstration de l'annexe A (pages A.5 et A.6) : une table produit (id, data
// jsonb), des index sur les propriétés de data, des requêtes filtrées, et le
// code Go généré par sqlc.
//
//	DATABASE_URL=postgres://postgres:demo@localhost:55435/postgres go run .
//
// Les données sont fabriquées de façon déterministe : les résultats sont les
// mêmes à chaque exécution.
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laurentpoirierfr/basic-knowledge/exemples/jsonb/internal/catalogue"
	"github.com/laurentpoirierfr/basic-knowledge/exemples/jsonb/internal/db"
)

//go:embed internal/db/schema.sql
var schema string

func main() {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	q := db.New(pool)

	if _, err := pool.Exec(ctx, "DROP TABLE IF EXISTS produit;\n"+schema); err != nil {
		log.Fatal(err)
	}

	// Quatre produits du catalogue, écrits par le code généré : data est une structure Go.
	produits := []db.CreerProduitParams{
		{ID: "p-moulin-manuel", Data: catalogue.Donnees{
			Libelle: "Moulin à café manuel", Categorie: "moulins", PrixCentimes: 3990, EAN: "3700000000017",
			Caracteristiques: map[string]any{"meule": "céramique", "electrique": false}}},
		{ID: "p-moulin-electrique", Data: catalogue.Donnees{
			Libelle: "Moulin à café électrique", Categorie: "moulins", PrixCentimes: 12900, EAN: "3700000000024",
			Caracteristiques: map[string]any{"meule": "acier", "electrique": true, "puissance_w": 150}}},
		{ID: "p-filtres", Data: catalogue.Donnees{
			Libelle: "Filtres papier n°4", Categorie: "filtres", PrixCentimes: 450,
			Caracteristiques: map[string]any{"taille": "4", "quantite": 100}}},
		{ID: "p-cafetiere", Data: catalogue.Donnees{
			Libelle: "Cafetière à piston", Categorie: "cafetieres", PrixCentimes: 2900,
			Caracteristiques: map[string]any{"contenance_l": 1.0, "matiere": "verre"}}},
	}
	for _, p := range produits {
		if err := q.CreerProduit(ctx, p); err != nil {
			log.Fatal(err)
		}
	}
	// 200 000 produits de remplissage, pour que les index servent vraiment.
	if _, err := pool.Exec(ctx, `
		INSERT INTO produit (id, data)
		SELECT 'g-' || lpad(g::text, 6, '0'), jsonb_strip_nulls(jsonb_build_object(
		  'libelle', 'Article ' || g,
		  'categorie', (ARRAY['moulins','cafetieres','filtres','tasses','accessoires'])[1 + g % 5],
		  'prix_centimes', 100 + (g * 37) % 20000,
		  'caracteristiques', CASE WHEN g % 5 = 0
		    THEN jsonb_build_object('meule', CASE WHEN g % 2 = 0 THEN 'acier' ELSE 'inox' END,
		                            'electrique', g % 3 = 0,
		                            'puissance_w', CASE WHEN g % 3 = 0 THEN 80 + (g % 6) * 10 END)
		    ELSE jsonb_build_object('couleur', (ARRAY['noir','blanc','rouge'])[1 + g % 3]) END))
		FROM generate_series(1, 200000) g;
		ANALYZE produit;`); err != nil {
		log.Fatal(err)
	}

	titre("1. Lire un produit : data arrive décodé dans une structure Go")
	p, err := q.Produit(ctx, "p-moulin-electrique")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s : %s, %d centimes, caractéristiques %v\n",
		p.ID, p.Data.Libelle, p.Data.PrixCentimes, p.Data.Caracteristiques)

	titre("2. Égalité et tri sur des propriétés : les 3 moulins les moins chers")
	moulins, err := q.ProduitsDeCategorie(ctx, db.ProduitsDeCategorieParams{Categorie: "moulins", Limite: 3})
	if err != nil {
		log.Fatal(err)
	}
	for _, m := range moulins {
		fmt.Printf("%s : %s, %d centimes\n", m.ID, m.Data.Libelle, m.Data.PrixCentimes)
	}
	plan(ctx, pool, "", `SELECT id, data FROM produit WHERE data->>'categorie' = 'moulins'
	                 ORDER BY (data->>'prix_centimes')::int LIMIT 3`)

	titre("3. Contenance : les produits à meule céramique")
	fragment, _ := json.Marshal(map[string]any{"caracteristiques": map[string]any{"meule": "céramique"}})
	contenant, err := q.ProduitsContenant(ctx, fragment)
	if err != nil {
		log.Fatal(err)
	}
	for _, c := range contenant {
		fmt.Printf("%s : %s\n", c.ID, c.Libelle)
	}
	plan(ctx, pool, "", `SELECT id FROM produit WHERE data @> '{"caracteristiques": {"meule": "céramique"}}'`)

	titre("4. Chemin SQL/JSON : les produits de plus de 140 W")
	puissants, err := q.ProduitsSelonChemin(ctx, "$.caracteristiques.puissance_w > 140")
	if err != nil {
		log.Fatal(err)
	}
	for _, c := range puissants {
		fmt.Printf("%s : %s\n", c.ID, c.Libelle)
	}
	plan(ctx, pool, "", `SELECT id FROM produit WHERE data @@ '$.caracteristiques.puissance_w > 140'`)
	plan(ctx, pool, "un chemin avec une égalité (== constante)",
		`SELECT id FROM produit WHERE data @@ '$.caracteristiques.meule == "céramique"'`)

	titre("5. Intervalle sur une propriété : index d'expression")
	forts, err := q.ProduitsPlusPuissantsQue(ctx, 140)
	if err != nil {
		log.Fatal(err)
	}
	for _, f := range forts {
		fmt.Printf("%s : %s, %d W\n", f.ID, f.Libelle, f.PuissanceW)
	}
	plan(ctx, pool, "", `SELECT id FROM produit WHERE (data->'caracteristiques'->>'puissance_w')::int > 140`)

	titre("6. Modifier une propriété, ajouter une étiquette deux fois")
	n, err := q.ModifierPrix(ctx, db.ModifierPrixParams{ID: "p-moulin-manuel", PrixCentimes: 3490})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("ModifierPrix : %d ligne modifiée\n", n)
	for range 2 {
		n, err := q.AjouterEtiquette(ctx, db.AjouterEtiquetteParams{ID: "p-moulin-manuel", Etiquette: "promo"})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("AjouterEtiquette(promo) : %d ligne modifiée\n", n)
	}
	p, err = q.Produit(ctx, "p-moulin-manuel")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s : %d centimes, étiquettes %v\n", p.ID, p.Data.PrixCentimes, p.Data.Etiquettes)

	titre("7. Contraintes : un EAN déjà pris, un produit sans catégorie")
	err = q.CreerProduit(ctx, db.CreerProduitParams{ID: "p-copie", Data: catalogue.Donnees{
		Libelle: "Copie", Categorie: "moulins", PrixCentimes: 100, EAN: "3700000000017"}})
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		fmt.Printf("même EAN, refusé : %s (%s)\n", pgErr.ConstraintName, pgErr.Code)
	}

	err = q.CreerProduit(ctx, db.CreerProduitParams{ID: "p-incomplet", Data: catalogue.Donnees{Libelle: "Sans catégorie"}})
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		fmt.Printf("un produit sans catégorie, refusé : %s\n", pgErr.ConstraintName)
	}

	_, err = pool.Exec(ctx, `INSERT INTO produit VALUES ('p-sans-cle', '{"libelle": "Sans catégorie", "prix_centimes": 500}')`)
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		fmt.Printf("un document sans la clé categorie, refusé : %s\n", pgErr.ConstraintName)
	}

	titre("8. Agréger sur des propriétés")
	stats, err := q.StatistiquesParCategorie(ctx)
	if err != nil {
		log.Fatal(err)
	}
	for _, s := range stats {
		fmt.Printf("%-12s %6d produits, de %5d à %5d centimes\n", s.Categorie, s.Produits, s.PrixMin, s.PrixMax)
	}
}

func titre(s string) { fmt.Printf("\n=== %s\n", s) }

// plan affiche le plan d'exécution d'une requête, sans les coûts estimés.
func plan(ctx context.Context, pool *pgxpool.Pool, libelle, requete string) {
	rows, err := pool.Query(ctx, "EXPLAIN (COSTS OFF) "+requete)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	if libelle == "" {
		fmt.Println("--- plan :")
	} else {
		fmt.Printf("--- plan, %s :\n", libelle)
	}
	for rows.Next() {
		var ligne string
		if err := rows.Scan(&ligne); err != nil {
			log.Fatal(err)
		}
		fmt.Println("    " + strings.TrimRight(ligne, " "))
	}
}
