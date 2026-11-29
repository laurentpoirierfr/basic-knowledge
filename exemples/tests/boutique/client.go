// Package boutique est le consommateur : son client de l'API de paiement.
package boutique

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
)

type Paiement struct {
	ID     string `json:"id"`
	Statut string `json:"statut"`
}

type ClientPaiement struct{ URL string }

// Payer demande le débit ; la boutique ne lit que id et statut.
func (c ClientPaiement) Payer(ctx context.Context, commande string, montant int, carte string) (Paiement, error) {
	corps, _ := json.Marshal(map[string]any{"commande": commande, "montantCentimes": montant, "carte": carte})
	req, _ := http.NewRequestWithContext(ctx, "POST", c.URL+"/paiements", bytes.NewReader(corps))
	rep, err := http.DefaultClient.Do(req)
	if err != nil {
		return Paiement{}, err
	}
	defer rep.Body.Close()
	var p Paiement
	err = json.NewDecoder(rep.Body).Decode(&p)
	return p, err
}
