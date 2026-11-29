package boutique

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/laurentpoirierfr/basic-knowledge/exemples/tests/contrats"
)

// TestClientSelonLeContrat teste le client de la boutique contre un faux
// paiement qui répond exactement ce que dit le contrat : le consommateur
// vérifie qu'il sait lire ce qu'il a demandé.
func TestClientSelonLeContrat(t *testing.T) {
	for _, i := range contrats.BoutiquePaiement().Interactions {
		t.Run(i.Description, func(t *testing.T) {
			faux := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				corps := map[string]any{}
				for k, v := range i.Reponse.Corps {
					if v == "<texte>" {
						v = "p-exemple"
					}
					corps[k] = v
				}
				w.WriteHeader(i.Reponse.Statut)
				json.NewEncoder(w).Encode(corps)
			}))
			defer faux.Close()
			p, err := ClientPaiement{URL: faux.URL}.Payer(context.Background(),
				i.Requete.Corps["commande"].(string), int(i.Requete.Corps["montantCentimes"].(float64)), i.Requete.Corps["carte"].(string))
			if err != nil {
				t.Fatal(err)
			}
			if p.Statut != i.Reponse.Corps["statut"] {
				t.Errorf("statut lu %q, attendu %v", p.Statut, i.Reponse.Corps["statut"])
			}
		})
	}
}
