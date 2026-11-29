// Démonstration du chapitre II.7 : pagination et recherche dans une API.
//
//  1. Le coût d'OFFSET : les lignes parcourues pour afficher une page.
//  2. Le curseur : la même page, en lisant 20 lignes.
//  3. Une commande arrive pendant qu'on parcourt les pages.
//  4. Un tri sans départage : des commandes perdues.
//  5. Filtrer par client : l'index composite.
//  6. Une API Go qui pagine par jeton.
//
// Les nombres de lignes parcourues viennent d'EXPLAIN ANALYZE et ne varient
// pas ; les durées varient d'une exécution à l'autre.
package main

import (
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// schemaSQL crée et remplit la table commande (schema.sql).
//
//go:embed schema.sql
var schemaSQL string

var (
	ctx = context.Background()
	db  *pgxpool.Pool
)

func verifier(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

// --- EXPLAIN ANALYZE ------------------------------------------------------------

type noeud struct {
	Type    string  `json:"Node Type"`
	Index   string  `json:"Index Name"`
	Lignes  float64 `json:"Actual Rows"`
	Filtre  float64 `json:"Rows Removed by Filter"`
	Enfants []noeud `json:"Plans"`
}

// lignesLues additionne les lignes produites et écartées par les nœuds qui
// lisent la table ou un index (les feuilles du plan).
func (n noeud) lignesLues() float64 {
	if len(n.Enfants) == 0 {
		return n.Lignes + n.Filtre
	}
	total := 0.0
	for _, e := range n.Enfants {
		total += e.lignesLues()
	}
	return total
}

func (n noeud) feuille() noeud {
	for len(n.Enfants) > 0 {
		n = n.Enfants[0]
	}
	return n
}

// expliquer renvoie le plan, et la durée médiane de trois exécutions.
func expliquer(sql string, args ...any) (noeud, time.Duration) {
	var durees []float64
	var plan noeud
	for range 3 {
		var brut []byte
		verifier(db.QueryRow(ctx, "EXPLAIN (ANALYZE, FORMAT JSON) "+sql, args...).Scan(&brut))
		var r []struct {
			Plan  noeud
			Duree float64 `json:"Execution Time"`
		}
		verifier(json.Unmarshal(brut, &r))
		plan = r[0].Plan
		durees = append(durees, r[0].Duree)
	}
	slices.Sort(durees)
	return plan, time.Duration(durees[1] * float64(time.Millisecond))
}

func ms(d time.Duration) string {
	if d < time.Millisecond {
		return "moins de 1 ms"
	}
	return fmt.Sprintf("environ %d ms", d.Round(time.Millisecond).Milliseconds())
}

// --- 1 et 2. OFFSET ou curseur ----------------------------------------------------

const parOffset = `SELECT id, cree_le FROM commande ORDER BY cree_le DESC, id DESC LIMIT 20 OFFSET $1`

const parCurseur = `SELECT id, cree_le FROM commande
	WHERE (cree_le, id) < ($1, $2)
	ORDER BY cree_le DESC, id DESC LIMIT 20`

func offsetCurseur() {
	fmt.Println("page   | OFFSET : lignes lues, durée           | curseur : lignes lues, durée")
	for _, page := range []int{1, 1000, 25000, 50000} {
		offset := (page - 1) * 20
		p1, d1 := expliquer(parOffset, offset)
		// Le curseur de la page : la dernière ligne de la page précédente.
		var cree time.Time
		var id int64
		if page == 1 {
			cree, id = time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC), 1<<62
		} else {
			verifier(db.QueryRow(ctx, `SELECT cree_le, id FROM commande ORDER BY cree_le DESC, id DESC
				LIMIT 1 OFFSET $1`, offset-1).Scan(&cree, &id))
		}
		p2, d2 := expliquer(parCurseur, cree, id)
		fmt.Printf("%6d | %9.0f lignes, %-20s | %3.0f lignes, %s\n", page, p1.lignesLues(), ms(d1), p2.lignesLues(), ms(d2))
	}
}

// --- 3. Une commande arrive entre deux pages -----------------------------------

func ids(sql string, args ...any) []int64 {
	r, err := db.Query(ctx, sql, args...)
	verifier(err)
	l, err := pgx.CollectRows(r, func(r pgx.CollectableRow) (int64, error) {
		var id int64
		var c time.Time
		err := r.Scan(&id, &c)
		return id, err
	})
	verifier(err)
	return l
}

func doublons(a, b []int64) []int64 {
	var d []int64
	for _, x := range b {
		if slices.Contains(a, x) {
			d = append(d, x)
		}
	}
	return d
}

func arrivee() {
	page1 := ids(parOffset, 0)
	var dernierCree time.Time
	verifier(db.QueryRow(ctx, `SELECT cree_le FROM commande WHERE id = $1`, page1[19]).Scan(&dernierCree))
	_, err := db.Exec(ctx, `INSERT INTO commande (client, statut, total_centimes, cree_le)
		VALUES ('client-7', 'PAYEE', 4990, timestamptz '2026-12-31 00:00:00+00')`)
	verifier(err)
	fmt.Println("Ana lit la page 1 ; une nouvelle commande arrive ; Ana demande la page 2")
	pageOffset := ids(parOffset, 20)
	pageCurseur := ids(parCurseur, dernierCree, page1[19])
	fmt.Printf("OFFSET 20 : la page 2 commence par %d, déjà vue en page 1 ; commandes en double : %d\n", pageOffset[0], len(doublons(page1, pageOffset)))
	fmt.Printf("curseur   : la page 2 commence par %d, la suivante ; commandes en double : %d\n", pageCurseur[0], len(doublons(page1, pageCurseur)))
	_, err = db.Exec(ctx, `DELETE FROM commande WHERE cree_le = timestamptz '2026-12-31 00:00:00+00'`)
	verifier(err)
}

// --- 4. Un tri sans départage --------------------------------------------------

func departage() {
	_, err := db.Exec(ctx, `CREATE TABLE lot (id int PRIMARY KEY, cree_le timestamptz NOT NULL);
		INSERT INTO lot SELECT g, timestamptz '2026-06-01' + (g / 3) * interval '1 minute'
		FROM generate_series(1, 50) AS g`)
	verifier(err)
	fmt.Println("50 commandes importées par lots : trois commandes par minute, même cree_le")
	parcourir := func(condition, ordre string) int {
		total := 0
		var cree time.Time = time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC)
		id := 1 << 30
		for {
			r, err := db.Query(ctx, `SELECT id, cree_le FROM lot WHERE `+condition+` ORDER BY `+ordre+` LIMIT 20`, cree, id)
			verifier(err)
			n := 0
			for r.Next() {
				verifier(r.Scan(&id, &cree))
				n++
			}
			total += n
			if n < 20 {
				return total
			}
		}
	}
	fmt.Printf("curseur sur cree_le seul       : %d commandes parcourues\n",
		parcourir(`cree_le < $1 AND $2::int IS NOT NULL`, `cree_le DESC`))
	fmt.Printf("curseur sur (cree_le, id)      : %d commandes parcourues\n",
		parcourir(`(cree_le, id) < ($1, $2)`, `cree_le DESC, id DESC`))
}

// --- 5. Filtrer par client -------------------------------------------------------

const parClient = `SELECT id, cree_le FROM commande WHERE client = $1
	ORDER BY cree_le DESC, id DESC LIMIT 20`

func filtrer() {
	avant, d1 := expliquer(parClient, "client-42")
	f := avant.feuille()
	fmt.Printf("index (cree_le DESC, id DESC)         : %s %s, %.0f lignes lues, %s\n", f.Type, f.Index, avant.lignesLues(), ms(d1))
	_, err := db.Exec(ctx, `CREATE INDEX commande_client_cree_le_idx ON commande (client, cree_le DESC, id DESC)`)
	verifier(err)
	apres, d2 := expliquer(parClient, "client-42")
	f = apres.feuille()
	fmt.Printf("index (client, cree_le DESC, id DESC) : %s %s, %.0f lignes lues, %s\n", f.Type, f.Index, apres.lignesLues(), ms(d2))
}

// --- 6. L'API -------------------------------------------------------------------

type curseur struct {
	Cree time.Time `json:"c"`
	ID   int64     `json:"i"`
}

func encoder(c curseur) string {
	j, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(j)
}

func decoder(s string) (curseur, error) {
	var c curseur
	j, err := base64.RawURLEncoding.DecodeString(s)
	if err == nil {
		err = json.Unmarshal(j, &c)
	}
	return c, err
}

type commandeJSON struct {
	ID            int64     `json:"id"`
	TotalCentimes int       `json:"totalCentimes"`
	CreeLe        time.Time `json:"creeLe"`
}

func api() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /commandes", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		limite, _ := strconv.Atoi(q.Get("limite"))
		limite = min(max(limite, 1), 100) // jamais plus de 100 par page
		c := curseur{Cree: time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC), ID: 1 << 62}
		if a := q.Get("apres"); a != "" {
			var err error
			if c, err = decoder(a); err != nil {
				http.Error(w, "curseur invalide", http.StatusBadRequest)
				return
			}
		}
		// On lit une ligne de plus que la page : elle dit s'il y a une suite.
		rows, err := db.Query(r.Context(), `SELECT id, total_centimes, cree_le FROM commande
			WHERE client = $1 AND (cree_le, id) < ($2, $3)
			ORDER BY cree_le DESC, id DESC LIMIT $4`, q.Get("client"), c.Cree, c.ID, limite+1)
		verifier(err)
		page, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (commandeJSON, error) {
			var cj commandeJSON
			err := r.Scan(&cj.ID, &cj.TotalCentimes, &cj.CreeLe)
			return cj, err
		})
		verifier(err)
		reponse := struct {
			Commandes []commandeJSON `json:"commandes"`
			Suivant   string         `json:"suivant,omitempty"`
		}{Commandes: page}
		if len(page) > limite {
			reponse.Commandes = page[:limite]
			dernier := page[limite-1]
			reponse.Suivant = encoder(curseur{dernier.CreeLe.UTC(), dernier.ID})
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(reponse)
	})
	return mux
}

func parcourirAPI() {
	h := api()
	chemin := "/commandes?client=client-42&limite=50"
	pages, total := 0, 0
	for chemin != "" {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", chemin, nil))
		var rep struct {
			Commandes []commandeJSON
			Suivant   string
		}
		verifier(json.NewDecoder(rec.Body).Decode(&rep))
		pages++
		total += len(rep.Commandes)
		if pages == 1 {
			fmt.Printf("GET %s\n  → %d commandes, \"suivant\": %q\n", chemin, len(rep.Commandes), rep.Suivant)
			brut, _ := base64.RawURLEncoding.DecodeString(rep.Suivant)
			fmt.Printf("  le jeton décodé : %s\n", brut)
		}
		chemin = ""
		if rep.Suivant != "" {
			chemin = "/commandes?client=client-42&limite=50&apres=" + rep.Suivant
		}
	}
	fmt.Printf("parcours complet : %d pages, %d commandes, la dernière page sans \"suivant\"\n", pages, total)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/commandes?client=client-42&apres=pas-un-jeton", nil))
	fmt.Printf("GET …&apres=pas-un-jeton → %d %s\n", rec.Code, strings.TrimSpace(rec.Body.String()))
}

func main() {
	var err error
	db, err = pgxpool.New(ctx, os.Getenv("BASE_URL"))
	verifier(err)
	defer db.Close()
	_, err = db.Exec(ctx, schemaSQL)
	verifier(err)

	fmt.Println("=== 1 et 2. Afficher une page de 20 commandes, les plus récentes d'abord")
	offsetCurseur()
	fmt.Println("\n=== 3. Une commande arrive entre deux pages")
	arrivee()
	fmt.Println("\n=== 4. Un tri sans départage")
	departage()
	fmt.Println("\n=== 5. Filtrer par client : 20 commandes de client-42, les plus récentes")
	filtrer()
	fmt.Println("\n=== 6. Une API qui pagine par jeton")
	parcourirAPI()
}
