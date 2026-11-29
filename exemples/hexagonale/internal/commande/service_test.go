package commande_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/laurentpoirierfr/basic-knowledge/exemples/hexagonale/internal/adaptateur/memoire"
	"github.com/laurentpoirierfr/basic-knowledge/exemples/hexagonale/internal/commande"
)

var midi = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

// nouveau branche le domaine sur les adaptateurs en mémoire : ni base, ni HTTP.
func nouveau() *commande.Service {
	b := memoire.NouvelleBoutique(map[string]int{"casque": 4990, "souris": 1990})
	return commande.NouveauService(b, b, memoire.HorlogeFixe(midi), &memoire.Sequence{})
}

func TestLivraisonOfferteAPartirDe50Euros(t *testing.T) {
	c, err := nouveau().Passer(context.Background(), "ana", []commande.Demande{{"casque", 2}})
	if err != nil {
		t.Fatal(err)
	}
	if c.FraisPortCentimes != 0 || c.TotalCentimes != 9980 {
		t.Errorf("frais %d, total %d ; attendu 0 et 9980", c.FraisPortCentimes, c.TotalCentimes)
	}
}

func TestFraisDePortSous50Euros(t *testing.T) {
	c, err := nouveau().Passer(context.Background(), "ana", []commande.Demande{{"souris", 1}})
	if err != nil {
		t.Fatal(err)
	}
	if c.FraisPortCentimes != 490 || c.TotalCentimes != 2480 {
		t.Errorf("frais %d, total %d ; attendu 490 et 2480", c.FraisPortCentimes, c.TotalCentimes)
	}
}

func TestDemandesRefusees(t *testing.T) {
	for nom, demandes := range map[string][]commande.Demande{
		"panier vide":     nil,
		"quantité nulle":  {{"casque", 0}},
		"quantité 11":     {{"casque", 11}},
		"produit inconnu": {{"licorne", 1}},
	} {
		if _, err := nouveau().Passer(context.Background(), "ana", demandes); !errors.Is(err, commande.ErrInvalide) {
			t.Errorf("%s : erreur %v, attendu ErrInvalide", nom, err)
		}
	}
}

func TestDateEtIdentifiantViennentDesPorts(t *testing.T) {
	s := nouveau()
	c, err := s.Passer(context.Background(), "ana", []commande.Demande{{"souris", 3}})
	if err != nil {
		t.Fatal(err)
	}
	if c.ID != "c-0001" || !c.PasseeLe.Equal(midi) {
		t.Errorf("id %s, date %s", c.ID, c.PasseeLe)
	}
	if _, err := s.Trouver(context.Background(), "c-0001"); err != nil {
		t.Errorf("commande enregistrée introuvable : %v", err)
	}
}
