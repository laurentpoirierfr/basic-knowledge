// Démonstration du chapitre II.5 : des erreurs métier et techniques, traduites
// en un seul endroit en réponses HTTP au format application/problem+json
// (RFC 9457).
//
// Une petite API de commandes est interrogée sur chaque cas d'erreur ; le
// programme affiche le code, les en-têtes utiles et le corps de chaque réponse,
// puis ce que le serveur a journalisé.
//
//	go run .
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
)

// ---------------------------------------------------------------------
// Le domaine : des erreurs métier, nommées et typées
// ---------------------------------------------------------------------

// Les erreurs métier sont des valeurs connues du domaine : le client peut y
// réagir, et elles ne sont pas des incidents.
var (
	ErrCommandeIntrouvable = errors.New("commande introuvable")
	ErrRuptureDeStock      = errors.New("rupture de stock")
	ErrVersionPerimee      = errors.New("la commande a été modifiée depuis votre lecture")
)

// ErrValidation porte une erreur par champ de la requête.
type ErrValidation struct{ Champs map[string]string }

func (e ErrValidation) Error() string { return "requête invalide" }

// ErrIndisponible est une erreur technique passagère : la base ne répond pas.
type ErrIndisponible struct {
	Cause        error
	ReessaiDansS int
}

func (e ErrIndisponible) Error() string { return "service indisponible : " + e.Cause.Error() }
func (e ErrIndisponible) Unwrap() error { return e.Cause }

// ---------------------------------------------------------------------
// Le format problem+json (RFC 9457)
// ---------------------------------------------------------------------

// Probleme est le corps d'une réponse d'erreur. Type est un identifiant stable,
// pour les programmes ; Title et Detail sont pour les humains.
type Probleme struct {
	Type     string          `json:"type"`
	Title    string          `json:"title"`
	Status   int             `json:"status"`
	Detail   string          `json:"detail,omitempty"`
	Instance string          `json:"instance,omitempty"`
	Erreurs  []ErreurDeChamp `json:"erreurs,omitempty"`
	// Membre d'extension (RFC 9457) : l'identifiant à citer au support.
	Correlation string `json:"correlationId,omitempty"`
}

// ErreurDeChamp désigne le champ fautif par un pointeur JSON (RFC 6901).
type ErreurDeChamp struct {
	Pointeur string `json:"pointeur"`
	Detail   string `json:"detail"`
}

const baseTypes = "https://api.boutique.example/problemes/"

// traduire est le seul endroit qui transforme une erreur en réponse HTTP.
func traduire(err error, r *http.Request) (Probleme, http.Header) {
	h := http.Header{}
	p := Probleme{Instance: r.URL.Path}
	var validation ErrValidation
	var indispo ErrIndisponible
	switch {
	case errors.As(err, &validation):
		p.Type, p.Title, p.Status = baseTypes+"requete-invalide", "La requête est invalide", http.StatusUnprocessableEntity
		for _, champ := range []string{"quantite", "produitId"} { // ordre stable
			if d, ok := validation.Champs[champ]; ok {
				p.Erreurs = append(p.Erreurs, ErreurDeChamp{"/" + champ, d})
			}
		}
	case errors.Is(err, ErrCommandeIntrouvable):
		p.Type, p.Title, p.Status = baseTypes+"commande-introuvable", "Commande introuvable", http.StatusNotFound
		p.Detail = "Aucune commande " + strings.TrimPrefix(r.URL.Path, "/commandes/") + " pour ce compte."
	case errors.Is(err, ErrRuptureDeStock):
		p.Type, p.Title, p.Status = baseTypes+"rupture-de-stock", "Rupture de stock", http.StatusConflict
		p.Detail = "Le produit p3 n'est plus disponible en quantité suffisante."
	case errors.Is(err, ErrVersionPerimee):
		p.Type, p.Title, p.Status = baseTypes+"version-perimee", "Version périmée", http.StatusPreconditionFailed
		p.Detail = err.Error()
	case errors.As(err, &indispo):
		p.Type, p.Title, p.Status = baseTypes+"indisponible", "Service momentanément indisponible", http.StatusServiceUnavailable
		h.Set("Retry-After", fmt.Sprint(indispo.ReessaiDansS))
	default:
		// Erreur inattendue : rien d'interne ne sort, tout part au journal.
		p.Type, p.Title, p.Status = "about:blank", "Erreur interne", http.StatusInternalServerError
	}
	return p, h
}

// ecrireErreur journalise l'erreur avec l'identifiant de corrélation, puis répond.
func ecrireErreur(w http.ResponseWriter, r *http.Request, err error) {
	p, h := traduire(err, r)
	correlation := r.Header.Get("Correlation-Id")
	p.Correlation = correlation
	niveau := slog.LevelInfo // une erreur métier n'est pas un incident
	if p.Status >= 500 {
		niveau = slog.LevelError
	}
	journal.Log(r.Context(), niveau, "requête en erreur", "statut", p.Status, "type", p.Type,
		"erreur", err.Error(), "correlation", correlation)
	maps.Copy(w.Header(), h)
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(p.Status)
	json.NewEncoder(w).Encode(p)
}

// ---------------------------------------------------------------------
// L'API : des gestionnaires qui renvoient des erreurs, sans connaître HTTP
// ---------------------------------------------------------------------

type gestionnaire func(w http.ResponseWriter, r *http.Request) error

func (g gestionnaire) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if v := recover(); v != nil {
			ecrireErreur(w, r, fmt.Errorf("panique : %v", v))
		}
	}()
	if err := g(w, r); err != nil {
		ecrireErreur(w, r, err)
	}
}

var journal *slog.Logger

// lignesDe simule la lecture des lignes d'une commande : aucune ici.
func lignesDe(string) []string { return []string{} }

func routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /commandes/{id}", gestionnaire(func(w http.ResponseWriter, r *http.Request) error {
		switch r.PathValue("id") {
		case "c42":
			w.Header().Set("Content-Type", "application/json")
			_, err := io.WriteString(w, `{"id":"c42","statut":"PAYEE"}`+"\n")
			return err
		case "c-base":
			return ErrIndisponible{Cause: errors.New("dial tcp 10.0.3.7:5432: connection refused"), ReessaiDansS: 5}
		case "c-bogue":
			lignes := lignesDe(r.PathValue("id"))
			_ = lignes[3] // un bogue : la commande n'a pas forcément quatre lignes
		}
		return fmt.Errorf("lecture de %s : %w", r.PathValue("id"), ErrCommandeIntrouvable)
	}))
	mux.Handle("POST /commandes", gestionnaire(func(w http.ResponseWriter, r *http.Request) error {
		var demande struct {
			ProduitID string `json:"produitId"`
			Quantite  int    `json:"quantite"`
		}
		if err := json.NewDecoder(r.Body).Decode(&demande); err != nil {
			return ErrValidation{Champs: map[string]string{"quantite": "corps JSON illisible"}}
		}
		champs := map[string]string{}
		if demande.Quantite < 1 {
			champs["quantite"] = "doit être au moins 1"
		}
		if demande.ProduitID == "" {
			champs["produitId"] = "obligatoire"
		}
		if len(champs) > 0 {
			return ErrValidation{Champs: champs}
		}
		if demande.Quantite > 2 {
			return fmt.Errorf("réservation de %d × %s : %w", demande.Quantite, demande.ProduitID, ErrRuptureDeStock)
		}
		w.Header().Set("Location", "/commandes/c43")
		w.WriteHeader(http.StatusCreated)
		return nil
	}))
	mux.Handle("PUT /commandes/{id}", gestionnaire(func(w http.ResponseWriter, r *http.Request) error {
		if r.Header.Get("If-Match") != `"v2"` {
			return ErrVersionPerimee
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	}))
	return mux
}

func main() {
	var traces bytes.Buffer
	journal = slog.New(slog.NewTextHandler(&traces, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey { // pas d'horodatage : une sortie identique à chaque exécution
				return slog.Attr{}
			}
			return a
		}}))
	srv := httptest.NewServer(routes())
	defer srv.Close()

	cas := []struct{ titre, methode, chemin, corps, ifMatch string }{
		{"1. Succès", "GET", "/commandes/c42", "", ""},
		{"2. Requête invalide : deux champs en erreur", "POST", "/commandes", `{"quantite": 0}`, ""},
		{"3. Ressource introuvable", "GET", "/commandes/c99", "", ""},
		{"4. Règle métier : rupture de stock", "POST", "/commandes", `{"produitId": "p3", "quantite": 5}`, ""},
		{"5. Conflit de version (chapitre I.4)", "PUT", "/commandes/c42", `{}`, `"v1"`},
		{"6. Erreur technique passagère : la base ne répond pas", "GET", "/commandes/c-base", "", ""},
		{"7. Bogue : une panique dans le gestionnaire", "GET", "/commandes/c-bogue", "", ""},
	}
	for i, c := range cas {
		req, _ := http.NewRequest(c.methode, srv.URL+c.chemin, strings.NewReader(c.corps))
		req.Header.Set("Correlation-Id", fmt.Sprintf("req-%02d", i+1))
		if c.ifMatch != "" {
			req.Header.Set("If-Match", c.ifMatch)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		corps, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		fmt.Printf("\n=== %s\n%s %s → %s\n", c.titre, c.methode, c.chemin, resp.Status)
		for _, h := range []string{"Content-Type", "Retry-After", "Location"} {
			if v := resp.Header.Get(h); v != "" {
				fmt.Printf("%s: %s\n", h, v)
			}
		}
		if len(corps) > 0 {
			var joli bytes.Buffer
			if json.Indent(&joli, corps, "", "  ") == nil {
				fmt.Println(joli.String())
			}
		}
	}
	fmt.Println("\n=== Journal du serveur")
	fmt.Print(traces.String())
}
