// Package commande est le domaine : les règles de la boutique pour passer une
// commande. Il n'importe que la bibliothèque standard : ni HTTP, ni SQL, ni JSON.
// Ce dont il a besoin du monde extérieur, il le décrit par des interfaces, les
// ports (ports.go), que d'autres paquets, les adaptateurs, implémentent.
package commande

import (
	"errors"
	"time"
)

// Les erreurs du domaine. Les adaptateurs les traduisent dans leur langage :
// un code HTTP, un code de sortie, un message.
var (
	ErrInvalide    = errors.New("commande invalide")
	ErrIntrouvable = errors.New("commande introuvable")
)

// Les règles de la boutique.
const (
	QuantiteMax         = 10
	FrancoCentimes      = 5000 // livraison offerte à partir de 50 €
	FraisDePortCentimes = 490
)

type Ligne struct {
	Produit      string
	Quantite     int
	PrixCentimes int
}

type Commande struct {
	ID                string
	Client            string
	Lignes            []Ligne
	FraisPortCentimes int
	TotalCentimes     int
	PasseeLe          time.Time
}

// Demande est ce que le client demande : des produits et des quantités. Le prix
// vient du catalogue, jamais du client.
type Demande struct {
	Produit  string
	Quantite int
}

// fraisDePort applique la règle du franco de port.
func fraisDePort(sousTotal int) int {
	if sousTotal >= FrancoCentimes {
		return 0
	}
	return FraisDePortCentimes
}
