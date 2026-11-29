// Démonstration du chapitre III.3 : architecture hexagonale.
//
// Le même domaine (internal/commande) est branché deux fois derrière le même
// adaptateur HTTP : une fois sur l'adaptateur en mémoire, une fois sur
// l'adaptateur PostgreSQL. Le même scénario de requêtes doit donner les mêmes
// réponses, au caractère près.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laurentpoirierfr/basic-knowledge/exemples/hexagonale/internal/adaptateur/memoire"
	"github.com/laurentpoirierfr/basic-knowledge/exemples/hexagonale/internal/adaptateur/postgres"
	"github.com/laurentpoirierfr/basic-knowledge/exemples/hexagonale/internal/adaptateur/web"
	"github.com/laurentpoirierfr/basic-knowledge/exemples/hexagonale/internal/commande"
)

var (
	midi = memoire.HorlogeFixe(time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC))
	prix = map[string]int{"casque": 4990, "souris": 1990}
)

var requetes = []struct{ methode, chemin, corps string }{
	{"POST", "/commandes", `{"client":"ana","lignes":[{"produit":"casque","quantite":2}]}`},
	{"POST", "/commandes", `{"client":"ana","lignes":[{"produit":"souris","quantite":1}]}`},
	{"POST", "/commandes", `{"client":"ana","lignes":[]}`},
	{"POST", "/commandes", `{"client":"ana","lignes":[{"produit":"licorne","quantite":1}]}`},
	{"GET", "/commandes/c-0001", ""},
	{"GET", "/commandes/c-9999", ""},
}

// scenario joue les requêtes contre le gestionnaire HTTP et renvoie, pour
// chacune, la requête, le code et le corps de la réponse.
func scenario(h http.Handler) []string {
	var lignes []string
	for _, q := range requetes {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(q.methode, q.chemin, strings.NewReader(q.corps)))
		lignes = append(lignes, fmt.Sprintf("%s %s %s\n  → %d %s", q.methode, q.chemin, q.corps,
			rec.Code, strings.TrimSpace(rec.Body.String())))
	}
	return lignes
}

func main() {
	ctx := context.Background()

	// Câblage 1 : le domaine sur l'adaptateur en mémoire.
	m := memoire.NouvelleBoutique(prix)
	enMemoire := scenario(web.Routes(commande.NouveauService(m, m, midi, &memoire.Sequence{})))

	// Câblage 2 : le même domaine sur l'adaptateur PostgreSQL.
	db, err := pgxpool.New(ctx, os.Getenv("BASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(ctx, postgres.Schema); err != nil {
		log.Fatal(err)
	}
	for code, p := range prix {
		if _, err := db.Exec(ctx, `INSERT INTO produit VALUES ($1, $2)`, code, p); err != nil {
			log.Fatal(err)
		}
	}
	pg := postgres.NouvelleBoutique(db)
	surPostgres := scenario(web.Routes(commande.NouveauService(pg, pg, midi, &memoire.Sequence{})))

	fmt.Println("=== 3. Le scénario HTTP, domaine branché sur l'adaptateur en mémoire")
	for _, l := range enMemoire {
		fmt.Println(l)
	}

	fmt.Println("\n=== 4. Le même scénario, domaine branché sur l'adaptateur PostgreSQL")
	identiques := 0
	for i := range enMemoire {
		if enMemoire[i] == surPostgres[i] {
			identiques++
		} else {
			fmt.Printf("différence :\n%s\n%s\n", enMemoire[i], surPostgres[i])
		}
	}
	fmt.Printf("réponses identiques à celles de l'adaptateur en mémoire : %d sur %d\n", identiques, len(enMemoire))
	var n int
	db.QueryRow(ctx, `SELECT count(*) FROM ligne_commande`).Scan(&n)
	fmt.Printf("lignes écrites dans la table ligne_commande : %d\n", n)
	if !slices.Equal(enMemoire, surPostgres) {
		os.Exit(1)
	}
}
