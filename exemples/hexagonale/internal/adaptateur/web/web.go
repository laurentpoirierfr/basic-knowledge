// Package web est un adaptateur entrant : il traduit HTTP et JSON en appels au
// service du domaine, et les erreurs du domaine en codes HTTP (chapitre II.5).
// Le format JSON est le sien : le domaine ne porte aucune étiquette json.
package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/laurentpoirierfr/basic-knowledge/exemples/hexagonale/internal/commande"
)

type demandeJSON struct {
	Client string `json:"client"`
	Lignes []struct {
		Produit  string `json:"produit"`
		Quantite int    `json:"quantite"`
	} `json:"lignes"`
}

type ligneJSON struct {
	Produit      string `json:"produit"`
	Quantite     int    `json:"quantite"`
	PrixCentimes int    `json:"prixCentimes"`
}

type commandeJSON struct {
	ID                string      `json:"id"`
	Client            string      `json:"client"`
	Lignes            []ligneJSON `json:"lignes"`
	FraisPortCentimes int         `json:"fraisPortCentimes"`
	TotalCentimes     int         `json:"totalCentimes"`
	PasseeLe          string      `json:"passeeLe"`
}

func versJSON(c commande.Commande) commandeJSON {
	r := commandeJSON{ID: c.ID, Client: c.Client, FraisPortCentimes: c.FraisPortCentimes,
		TotalCentimes: c.TotalCentimes, PasseeLe: c.PasseeLe.UTC().Format(time.RFC3339)}
	for _, l := range c.Lignes {
		r.Lignes = append(r.Lignes, ligneJSON(l))
	}
	return r
}

func Routes(s *commande.Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /commandes", func(w http.ResponseWriter, r *http.Request) {
		var d demandeJSON
		if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
			probleme(w, http.StatusBadRequest, "JSON illisible", err.Error())
			return
		}
		var demandes []commande.Demande
		for _, l := range d.Lignes {
			demandes = append(demandes, commande.Demande{Produit: l.Produit, Quantite: l.Quantite})
		}
		c, err := s.Passer(r.Context(), d.Client, demandes)
		if err != nil {
			erreur(w, err)
			return
		}
		w.Header().Set("Location", "/commandes/"+c.ID)
		repondre(w, http.StatusCreated, versJSON(c))
	})
	mux.HandleFunc("GET /commandes/{id}", func(w http.ResponseWriter, r *http.Request) {
		c, err := s.Trouver(r.Context(), r.PathValue("id"))
		if err != nil {
			erreur(w, err)
			return
		}
		repondre(w, http.StatusOK, versJSON(c))
	})
	return mux
}

// erreur traduit une erreur du domaine en réponse HTTP.
func erreur(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, commande.ErrInvalide):
		probleme(w, http.StatusUnprocessableEntity, "Commande invalide", err.Error())
	case errors.Is(err, commande.ErrIntrouvable):
		probleme(w, http.StatusNotFound, "Commande introuvable", "")
	default:
		probleme(w, http.StatusInternalServerError, "Erreur interne", "")
	}
}

func probleme(w http.ResponseWriter, statut int, titre, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(statut)
	json.NewEncoder(w).Encode(struct {
		Title  string `json:"title"`
		Status int    `json:"status"`
		Detail string `json:"detail,omitempty"`
	}{titre, statut, detail})
}

func repondre(w http.ResponseWriter, statut int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statut)
	json.NewEncoder(w).Encode(v)
}
