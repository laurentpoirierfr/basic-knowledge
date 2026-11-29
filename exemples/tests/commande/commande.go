// Package commande calcule le total d'une commande : sous-total, remise,
// frais de port. Pur calcul, sans base ni réseau : il se teste en
// microsecondes.
package commande

import (
	"errors"
	"fmt"
)

var ErrCodeInconnu = errors.New("code promotionnel inconnu")

type Ligne struct {
	Produit      string
	Quantite     int
	PrixCentimes int
}

type Total struct {
	SousTotal, Remise, FraisPort, Total int // en centimes
}

const (
	francoCentimes      = 5000 // livraison offerte à partir de 50 €, remise déduite
	fraisDePortCentimes = 490
)

// Calculer applique la remise du code promotionnel (10 % pour BIENVENUE10,
// arrondie au centime inférieur), puis les frais de port.
func Calculer(lignes []Ligne, code string) (Total, error) {
	var t Total
	for _, l := range lignes {
		if l.Quantite < 1 {
			return Total{}, fmt.Errorf("quantité %d pour %s", l.Quantite, l.Produit)
		}
		t.SousTotal += l.Quantite * l.PrixCentimes
	}
	switch code {
	case "":
	case "BIENVENUE10":
		t.Remise = t.SousTotal / 10
	default:
		return Total{}, fmt.Errorf("%w : %s", ErrCodeInconnu, code)
	}
	if t.SousTotal-t.Remise < francoCentimes {
		t.FraisPort = fraisDePortCentimes
	}
	t.Total = t.SousTotal - t.Remise + t.FraisPort
	return t, nil
}
