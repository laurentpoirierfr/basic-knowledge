// Démonstration du chapitre I.4 : verrouillage optimiste et pessimiste
// sur une API HTTP en Go, adossée à PostgreSQL.
//
// Deux administrateurs, Alice et Bob, modifient la même fiche produit
// depuis le back-office. Le programme rejoue trois scénarios :
//
//  1. sans contrôle : la modification de Bob est perdue ;
//  2. verrouillage optimiste (ETag / If-Match) : Alice reçoit 412,
//     recharge la fiche et réapplique sa modification ;
//  3. verrouillage pessimiste (verrou d'édition avec expiration) :
//     Bob reçoit 423 tant qu'Alice édite.
//
//	DATABASE_URL=postgres://postgres:demo@localhost:55433/postgres go run .
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Produit est la fiche éditée dans le back-office.
type Produit struct {
	ID          int64   `json:"id"`
	Libelle     string  `json:"libelle"`
	Description string  `json:"description"`
	Prix        float64 `json:"prix"`
}

// API expose les fiches produit.
type API struct{ pool *pgxpool.Pool }

func (a *API) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /produits/{id}", a.lire)
	mux.HandleFunc("PUT /naif/produits/{id}", a.ecrireSansControle)
	mux.HandleFunc("PUT /produits/{id}", a.ecrireAvecIfMatch)
	mux.HandleFunc("POST /produits/{id}/verrou", a.verrouiller)
	mux.HandleFunc("DELETE /produits/{id}/verrou", a.deverrouiller)
	return mux
}

// lire renvoie la fiche et sa version dans l'en-tête ETag.
func (a *API) lire(w http.ResponseWriter, r *http.Request) {
	var p Produit
	var version int64
	err := a.pool.QueryRow(r.Context(),
		`SELECT id, libelle, description, prix::float8, version FROM produit WHERE id = $1`,
		r.PathValue("id")).Scan(&p.ID, &p.Libelle, &p.Description, &p.Prix, &version)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "produit inconnu", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("ETag", etag(version))
	json.NewEncoder(w).Encode(p)
}

// ecrireSansControle remplace la fiche, quoi qu'il se soit passé depuis la lecture.
func (a *API) ecrireSansControle(w http.ResponseWriter, r *http.Request) {
	var p Produit
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	_, err := a.pool.Exec(r.Context(),
		`UPDATE produit SET libelle = $2, description = $3, prix = $4, version = version + 1
		 WHERE id = $1`, r.PathValue("id"), p.Libelle, p.Description, p.Prix)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ecrireAvecIfMatch n'écrit que si la fiche est encore dans la version lue.
func (a *API) ecrireAvecIfMatch(w http.ResponseWriter, r *http.Request) {
	attendue, ok := versionDe(r.Header.Get("If-Match"))
	if !ok {
		http.Error(w, "en-tête If-Match obligatoire", http.StatusPreconditionRequired) // 428
		return
	}
	var p Produit
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	qui := r.Header.Get("X-Utilisateur")
	var nouvelle int64
	err := a.pool.QueryRow(r.Context(),
		`UPDATE produit SET libelle = $3, description = $4, prix = $5, version = version + 1
		 WHERE id = $1 AND version = $2
		   AND (verrou_par IS NULL OR verrou_expire < now() OR verrou_par = $6)
		 RETURNING version`,
		r.PathValue("id"), attendue, p.Libelle, p.Description, p.Prix, qui).Scan(&nouvelle)
	if errors.Is(err, pgx.ErrNoRows) {
		// Aucune ligne : quelqu'un d'autre édite la fiche, ou elle a changé depuis la lecture.
		var detenteur string
		_ = a.pool.QueryRow(r.Context(),
			`SELECT coalesce(verrou_par, '') FROM produit
			 WHERE id = $1 AND verrou_expire > now() AND verrou_par <> $2`,
			r.PathValue("id"), qui).Scan(&detenteur)
		if detenteur != "" {
			http.Error(w, "fiche en cours d'édition par "+detenteur, http.StatusLocked) // 423
			return
		}
		http.Error(w, "la fiche a été modifiée depuis votre lecture", http.StatusPreconditionFailed) // 412
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("ETag", etag(nouvelle))
	w.WriteHeader(http.StatusNoContent)
}

// verrouiller pose un verrou d'édition de cinq minutes au nom de l'utilisateur.
func (a *API) verrouiller(w http.ResponseWriter, r *http.Request) {
	qui := r.Header.Get("X-Utilisateur")
	var detenteur string
	err := a.pool.QueryRow(r.Context(), `
		UPDATE produit
		SET verrou_par = $2, verrou_expire = now() + interval '5 minutes'
		WHERE id = $1
		  AND (verrou_par IS NULL OR verrou_expire < now() OR verrou_par = $2)
		RETURNING verrou_par`, r.PathValue("id"), qui).Scan(&detenteur)
	if errors.Is(err, pgx.ErrNoRows) {
		_ = a.pool.QueryRow(r.Context(),
			`SELECT verrou_par FROM produit WHERE id = $1`, r.PathValue("id")).Scan(&detenteur)
		http.Error(w, "fiche en cours d'édition par "+detenteur, http.StatusLocked) // 423
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// deverrouiller libère le verrou, seulement pour son détenteur.
func (a *API) deverrouiller(w http.ResponseWriter, r *http.Request) {
	_, err := a.pool.Exec(r.Context(),
		`UPDATE produit SET verrou_par = NULL, verrou_expire = NULL
		 WHERE id = $1 AND verrou_par = $2`, r.PathValue("id"), r.Header.Get("X-Utilisateur"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func etag(version int64) string { return `"v` + strconv.FormatInt(version, 10) + `"` }

func versionDe(ifMatch string) (int64, bool) {
	v, err := strconv.ParseInt(strings.TrimSuffix(strings.TrimPrefix(ifMatch, `"v`), `"`), 10, 64)
	return v, err == nil
}

// ---------------------------------------------------------------------
// Les clients : Alice et Bob dans le back-office
// ---------------------------------------------------------------------

type Client struct {
	nom  string
	base string
}

func (c Client) lire() (Produit, string) {
	resp, err := http.Get(c.base + "/produits/1")
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	var p Produit
	json.NewDecoder(resp.Body).Decode(&p)
	return p, resp.Header.Get("ETag")
}

func (c Client) envoyer(methode, chemin, ifMatch string, corps any) (int, string) {
	var b bytes.Buffer
	if corps != nil {
		json.NewEncoder(&b).Encode(corps)
	}
	req, _ := http.NewRequest(methode, c.base+chemin, &b)
	req.Header.Set("X-Utilisateur", c.nom)
	if ifMatch != "" {
		req.Header.Set("If-Match", ifMatch)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	var msg bytes.Buffer
	msg.ReadFrom(resp.Body)
	return resp.StatusCode, strings.TrimSpace(msg.String())
}

func etape(qui, action string, code int, detail string) {
	ligne := fmt.Sprintf("  %-6s %-46s → %d %s", qui, action, code, http.StatusText(code))
	if detail != "" {
		ligne += " : " + detail
	}
	fmt.Println(ligne)
}

func main() {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	srv := httptest.NewServer((&API{pool: pool}).routes())
	defer srv.Close()
	alice, bob := Client{"alice", srv.URL}, Client{"bob", srv.URL}

	// ===== 1. Sans contrôle =====
	initialiser(ctx, pool)
	fmt.Println("1. Sans contrôle")
	pa, _ := alice.lire()
	pb, _ := bob.lire()
	etape("alice", "ouvre la fiche", 200, "")
	etape("bob", "ouvre la fiche", 200, "")
	pb.Description = "Meules coniques en céramique, 40 réglages."
	code, msg := bob.envoyer("PUT", "/naif/produits/1", "", pb)
	etape("bob", "corrige la description et enregistre", code, msg)
	pa.Prix = 34.90
	code, msg = alice.envoyer("PUT", "/naif/produits/1", "", pa)
	etape("alice", "baisse le prix et enregistre", code, msg)
	bilan(alice)

	// ===== 2. Verrouillage optimiste =====
	initialiser(ctx, pool)
	fmt.Println("\n2. Verrouillage optimiste : ETag et If-Match")
	pa, eta := alice.lire()
	pb, etb := bob.lire()
	etape("alice", "ouvre la fiche, ETag "+eta, 200, "")
	etape("bob", "ouvre la fiche, ETag "+etb, 200, "")
	pb.Description = "Meules coniques en céramique, 40 réglages."
	code, msg = bob.envoyer("PUT", "/produits/1", etb, pb)
	etape("bob", "enregistre avec If-Match "+etb, code, msg)
	pa.Prix = 34.90
	code, msg = alice.envoyer("PUT", "/produits/1", eta, pa)
	etape("alice", "enregistre avec If-Match "+eta, code, msg)
	pa, eta = alice.lire()
	pa.Prix = 34.90
	etape("alice", "recharge la fiche (ETag "+eta+"), refait son prix", 200, "")
	code, msg = alice.envoyer("PUT", "/produits/1", eta, pa)
	etape("alice", "enregistre avec If-Match "+eta, code, msg)
	code, msg = alice.envoyer("PUT", "/produits/1", "", pa)
	etape("alice", "enregistre sans If-Match", code, msg)
	bilan(alice)

	// ===== 3. Verrouillage pessimiste =====
	initialiser(ctx, pool)
	fmt.Println("\n3. Verrouillage pessimiste : verrou d'édition de 5 minutes")
	code, msg = alice.envoyer("POST", "/produits/1/verrou", "", nil)
	etape("alice", "demande le verrou d'édition", code, msg)
	code, msg = bob.envoyer("POST", "/produits/1/verrou", "", nil)
	etape("bob", "demande le verrou d'édition", code, msg)
	pb, etb = bob.lire()
	pb.Description = "Meules coniques en céramique, 40 réglages."
	code, msg = bob.envoyer("PUT", "/produits/1", etb, pb)
	etape("bob", "enregistre quand même, avec If-Match "+etb, code, msg)
	pa, eta = alice.lire()
	pa.Prix = 34.90
	code, msg = alice.envoyer("PUT", "/produits/1", eta, pa)
	etape("alice", "baisse le prix et enregistre", code, msg)
	code, msg = alice.envoyer("DELETE", "/produits/1/verrou", "", nil)
	etape("alice", "libère le verrou", code, msg)
	code, msg = bob.envoyer("POST", "/produits/1/verrou", "", nil)
	etape("bob", "demande le verrou d'édition", code, msg)
	bilan(alice)
}

func bilan(c Client) {
	p, e := c.lire()
	fmt.Printf("  → fiche finale (ETag %s) : prix %.2f €, description « %s »\n", e, p.Prix, p.Description)
}

func initialiser(ctx context.Context, pool *pgxpool.Pool) {
	_, err := pool.Exec(ctx, `
		DROP TABLE IF EXISTS produit;
		CREATE TABLE produit (
		  id             bigint PRIMARY KEY,
		  libelle        text          NOT NULL,
		  description    text          NOT NULL,
		  prix           numeric(10,2) NOT NULL,
		  version        bigint        NOT NULL DEFAULT 1,   -- verrouillage optimiste
		  verrou_par     text,                               -- verrouillage pessimiste
		  verrou_expire  timestamptz
		);
		INSERT INTO produit (id, libelle, description, prix)
		VALUES (1, 'Moulin à café manuel', 'Meules coniques en céramique.', 39.90);`)
	if err != nil {
		log.Fatal(err)
	}
}
