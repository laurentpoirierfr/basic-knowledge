// Package paiement est le fournisseur : l'API qui débite les cartes.
package paiement

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync/atomic"
)

// ChampStatut est le nom du champ de statut dans la réponse. La variable
// d'environnement PAIEMENT_V2 simule une évolution malheureuse : l'équipe du
// paiement le renomme en "etat".
func ChampStatut() string {
	if os.Getenv("PAIEMENT_V2") != "" {
		return "etat"
	}
	return "statut"
}

func Routes() http.Handler {
	var n atomic.Int64
	mux := http.NewServeMux()
	mux.HandleFunc("POST /paiements", func(w http.ResponseWriter, r *http.Request) {
		var d struct {
			Commande        string
			MontantCentimes int
			Carte           string
		}
		if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if d.Carte == "refusée" {
			w.WriteHeader(http.StatusPaymentRequired)
			json.NewEncoder(w).Encode(map[string]any{ChampStatut(): "REFUSE"})
			return
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]any{
			"id": fmt.Sprintf("p%d", n.Add(1)), ChampStatut(): "ACCEPTE", "montantCentimes": d.MontantCentimes,
		})
	})
	return mux
}
