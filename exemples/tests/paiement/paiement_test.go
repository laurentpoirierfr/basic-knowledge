package paiement

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/laurentpoirierfr/basic-knowledge/exemples/tests/contrats"
)

// TestPaiementAccepte est le test de l'équipe du paiement. Il suit ses propres
// choix : quand elle renomme le champ, elle met aussi à jour ce test.
func TestPaiementAccepte(t *testing.T) {
	rec := httptest.NewRecorder()
	Routes().ServeHTTP(rec, httptest.NewRequest("POST", "/paiements",
		strings.NewReader(`{"commande":"c1","montantCentimes":4990,"carte":"valide"}`)))
	var corps map[string]any
	json.NewDecoder(rec.Body).Decode(&corps)
	if rec.Code != http.StatusCreated || corps[ChampStatut()] != "ACCEPTE" {
		t.Errorf("réponse %d %v", rec.Code, corps)
	}
}

// TestContratBoutique rejoue le contrat écrit par la boutique contre la
// vraie API du paiement.
func TestContratBoutique(t *testing.T) {
	c := contrats.BoutiquePaiement()
	for _, i := range c.Interactions {
		t.Run(i.Description, func(t *testing.T) {
			corps, _ := json.Marshal(i.Requete.Corps)
			rec := httptest.NewRecorder()
			Routes().ServeHTTP(rec, httptest.NewRequest(i.Requete.Methode, i.Requete.Chemin, strings.NewReader(string(corps))))
			var reponse map[string]any
			json.NewDecoder(rec.Body).Decode(&reponse)
			for _, e := range i.Verifier(rec.Code, reponse) {
				t.Errorf("contrat de %s non respecté : %s", c.Consommateur, e)
			}
		})
	}
}
