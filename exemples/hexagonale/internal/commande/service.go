package commande

import (
	"context"
	"fmt"
)

// Service est le port entrant : ce que le domaine sait faire. Les adaptateurs
// entrants (HTTP, ligne de commande, consommateur de messages) l'appellent.
type Service struct {
	catalogue Catalogue
	depot     Depot
	horloge   Horloge
	ids       Identifiants
}

func NouveauService(catalogue Catalogue, depot Depot, horloge Horloge, ids Identifiants) *Service {
	return &Service{catalogue: catalogue, depot: depot, horloge: horloge, ids: ids}
}

// Passer vérifie la demande, prend les prix du catalogue, calcule les frais de
// port et le total, puis enregistre la commande.
func (s *Service) Passer(ctx context.Context, client string, demandes []Demande) (Commande, error) {
	if len(demandes) == 0 {
		return Commande{}, fmt.Errorf("%w : le panier est vide", ErrInvalide)
	}
	c := Commande{Client: client}
	sousTotal := 0
	for _, d := range demandes {
		if d.Quantite < 1 || d.Quantite > QuantiteMax {
			return Commande{}, fmt.Errorf("%w : quantité %d pour %q, attendu de 1 à %d",
				ErrInvalide, d.Quantite, d.Produit, QuantiteMax)
		}
		prix, trouve, err := s.catalogue.Prix(ctx, d.Produit)
		if err != nil {
			return Commande{}, err
		}
		if !trouve {
			return Commande{}, fmt.Errorf("%w : produit %q inconnu", ErrInvalide, d.Produit)
		}
		c.Lignes = append(c.Lignes, Ligne{Produit: d.Produit, Quantite: d.Quantite, PrixCentimes: prix})
		sousTotal += prix * d.Quantite
	}
	c.FraisPortCentimes = fraisDePort(sousTotal)
	c.TotalCentimes = sousTotal + c.FraisPortCentimes
	c.ID = s.ids.Nouveau()
	c.PasseeLe = s.horloge.Maintenant()
	if err := s.depot.Enregistrer(ctx, c); err != nil {
		return Commande{}, err
	}
	return c, nil
}

func (s *Service) Trouver(ctx context.Context, id string) (Commande, error) {
	return s.depot.Trouver(ctx, id)
}
