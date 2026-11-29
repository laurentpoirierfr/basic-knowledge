// Démonstration du chapitre III.4 : découper un système.
//
//  1. Le coût d'un appel entre modules : en mémoire, ou par HTTP.
//  2. La disponibilité d'une commande qui dépend de plusieurs services.
//  3. Des frontières de module que PostgreSQL fait respecter.
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// schemaSQL crée un schéma et un rôle par module (schema.sql).
//
//go:embed schema.sql
var schemaSQL string

var ctx = context.Background()

// --- 1. Un appel en mémoire, un appel par le réseau -------------------------

// Catalogue est l'API du module catalogue, vue par le module commande.
type Catalogue interface {
	Prix(produit string) (int, error)
}

// catalogueLocal : le module est dans le même programme, un appel de fonction.
type catalogueLocal map[string]int

func (c catalogueLocal) Prix(p string) (int, error) {
	prix, ok := c[p]
	if !ok {
		return 0, errors.New("produit inconnu")
	}
	return prix, nil
}

// catalogueHTTP : le même module, devenu un service joint par HTTP.
type catalogueHTTP struct {
	client *http.Client
	url    string
}

func (c catalogueHTTP) Prix(p string) (int, error) {
	rep, err := c.client.Get(c.url + "/prix/" + p)
	if err != nil {
		return 0, err
	}
	defer rep.Body.Close()
	var corps struct{ Centimes int }
	if err := json.NewDecoder(rep.Body).Decode(&corps); err != nil {
		return 0, err
	}
	return corps.Centimes, nil
}

func dureeMoyenne(c Catalogue, n int) time.Duration {
	debut := time.Now()
	for range n {
		if _, err := c.Prix("casque"); err != nil {
			log.Fatal(err)
		}
	}
	return time.Since(debut) / time.Duration(n)
}

// arrondi garde deux chiffres significatifs : les mesures varient d'une
// exécution à l'autre, seul l'ordre de grandeur compte.
func arrondi(d time.Duration) string {
	switch {
	case d < time.Microsecond:
		return fmt.Sprintf("%d ns", arrondir(int(d.Nanoseconds())))
	default:
		return fmt.Sprintf("%d µs", arrondir(int(d.Microseconds())))
	}
}

func arrondir(n int) int {
	p := 1
	for n/p >= 100 {
		p *= 10
	}
	return n / p * p
}

func appels() {
	local := catalogueLocal{"casque": 4990}
	serveur := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		prix, _ := local.Prix(r.URL.Path[len("/prix/"):])
		json.NewEncoder(w).Encode(struct{ Centimes int }{prix})
	}))
	defer serveur.Close()
	distant := catalogueHTTP{client: serveur.Client(), url: serveur.URL}

	enMemoire := dureeMoyenne(local, 200_000)
	parHTTP := dureeMoyenne(distant, 5_000)
	fmt.Printf("appel en mémoire (même programme)           : environ %s\n", arrondi(enMemoire))
	fmt.Printf("appel HTTP (même machine, connexion gardée) : environ %s, soit environ %d fois plus\n",
		arrondi(parHTTP), arrondir(int(parHTTP/enMemoire)))
	fmt.Println("et ce, sans réseau réel, sans TLS, sans base, sans panne")
}

// --- 2. Disponibilité composée ----------------------------------------------

func disponibilite() {
	const (
		commandes = 100_000
		dispo     = 0.99 // chaque service répond 99 % du temps
	)
	r := rand.New(rand.NewPCG(1, 2)) // graine fixe : même résultat à chaque exécution
	for _, k := range []int{1, 3, 5, 8} {
		reussies := 0
		for range commandes {
			ok := true
			for range k {
				if r.Float64() >= dispo {
					ok = false
				}
			}
			if ok {
				reussies++
			}
		}
		theorique := 1.0
		for range k {
			theorique *= dispo
		}
		fmt.Printf("%d service(s) appelé(s) : %5.2f %% de commandes réussies (calcul : %5.2f %%), %5d perdues sur %d\n",
			k, 100*float64(reussies)/commandes, 100*theorique, commandes-reussies, commandes)
	}
}

// --- 3. Des frontières que la base fait respecter ---------------------------

func frontieres(adminURL, commandeURL string) {
	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		log.Fatal(err)
	}
	defer admin.Close(ctx)
	if _, err := admin.Exec(ctx, schemaSQL); err != nil {
		log.Fatal(err)
	}

	// Le module commande se connecte avec son propre rôle.
	cmd, err := pgx.Connect(ctx, commandeURL)
	if err != nil {
		log.Fatal(err)
	}
	defer cmd.Close(ctx)

	essai := func(titre, sql string) {
		var v any
		err := cmd.QueryRow(ctx, sql).Scan(&v)
		var pgErr *pgconn.PgError
		switch {
		case errors.As(err, &pgErr):
			fmt.Printf("%s\n  %s\n  → REFUS %s : %s\n", titre, sql, pgErr.Code, pgErr.Message)
		case err != nil:
			log.Fatal(err)
		default:
			fmt.Printf("%s\n  %s\n  → %v\n", titre, sql, v)
		}
	}
	essai("le module commande lit ses propres tables :",
		`SELECT count(*) FROM commande.ligne`)
	essai("il lit directement la table du stock :",
		`SELECT disponible FROM stock.article WHERE produit = 'casque'`)
	essai("il joint ses lignes à la table du stock :",
		`SELECT sum(a.disponible) FROM commande.ligne l JOIN stock.article a USING (produit)`)
	essai("il modifie le stock :",
		`UPDATE stock.article SET disponible = 0 RETURNING produit`)
	essai("il passe par l'API publique du module stock :",
		`SELECT stock.disponible('casque')`)
}

func main() {
	fmt.Println("=== 1. Appeler le module catalogue : en mémoire ou par HTTP")
	appels()

	fmt.Println("\n=== 2. Chaque service appelé ajoute ses pannes (chacun disponible à 99 %)")
	disponibilite()

	fmt.Println("\n=== 3. Des frontières de module que PostgreSQL fait respecter")
	frontieres(os.Getenv("ADMIN_URL"), os.Getenv("COMMANDE_URL"))
}
