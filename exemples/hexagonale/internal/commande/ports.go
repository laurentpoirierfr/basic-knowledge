package commande

import (
	"context"
	"time"
)

// Les ports sortants : ce dont le domaine a besoin, décrit avec ses mots à lui.
// Ils sont déclarés ici, chez celui qui s'en sert, et non chez ceux qui les
// implémentent.

// Catalogue donne le prix courant d'un produit.
type Catalogue interface {
	Prix(ctx context.Context, produit string) (centimes int, trouve bool, err error)
}

// Depot enregistre et retrouve les commandes. Trouver renvoie ErrIntrouvable
// quand la commande n'existe pas.
type Depot interface {
	Enregistrer(ctx context.Context, c Commande) error
	Trouver(ctx context.Context, id string) (Commande, error)
}

// Horloge et Identifiants sont aussi des ports : le domaine ne lit pas l'heure
// ni ne tire d'identifiant lui-même, ce qui rend ses tests déterministes.
type Horloge interface{ Maintenant() time.Time }

type Identifiants interface{ Nouveau() string }
