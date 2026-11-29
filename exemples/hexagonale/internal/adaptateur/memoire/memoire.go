// Package memoire est un adaptateur sortant : catalogue et dépôt en mémoire,
// horloge fixe et identifiants séquentiels. Il sert aux tests et aux
// démonstrations, sans base de données.
package memoire

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/laurentpoirierfr/basic-knowledge/exemples/hexagonale/internal/commande"
)

type Boutique struct {
	mu        sync.Mutex
	prix      map[string]int
	commandes map[string]commande.Commande
}

func NouvelleBoutique(prix map[string]int) *Boutique {
	return &Boutique{prix: prix, commandes: map[string]commande.Commande{}}
}

func (b *Boutique) Prix(_ context.Context, produit string) (int, bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	p, ok := b.prix[produit]
	return p, ok, nil
}

func (b *Boutique) Enregistrer(_ context.Context, c commande.Commande) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.commandes[c.ID] = c
	return nil
}

func (b *Boutique) Trouver(_ context.Context, id string) (commande.Commande, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	c, ok := b.commandes[id]
	if !ok {
		return commande.Commande{}, commande.ErrIntrouvable
	}
	return c, nil
}

// HorlogeFixe donne toujours la même heure.
type HorlogeFixe time.Time

func (h HorlogeFixe) Maintenant() time.Time { return time.Time(h) }

// Sequence donne c-0001, c-0002, …
type Sequence struct {
	mu sync.Mutex
	n  int
}

func (s *Sequence) Nouveau() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.n++
	return fmt.Sprintf("c-%04d", s.n)
}
