// Package postgres est un adaptateur sortant : catalogue et dépôt sur
// PostgreSQL, avec pgx. Lui seul connaît les tables et le SQL.
package postgres

import (
	"context"
	_ "embed"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laurentpoirierfr/basic-knowledge/exemples/hexagonale/internal/commande"
)

// Schema crée les tables de l'adaptateur (schema.sql).
//
//go:embed schema.sql
var Schema string

type Boutique struct{ db *pgxpool.Pool }

func NouvelleBoutique(db *pgxpool.Pool) *Boutique { return &Boutique{db: db} }

func (b *Boutique) Prix(ctx context.Context, produit string) (int, bool, error) {
	var p int
	err := b.db.QueryRow(ctx, `SELECT prix_centimes FROM produit WHERE code = $1`, produit).Scan(&p)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	return p, err == nil, err
}

// Enregistrer écrit la commande et ses lignes dans une seule transaction.
func (b *Boutique) Enregistrer(ctx context.Context, c commande.Commande) error {
	return pgx.BeginFunc(ctx, b.db, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO commande VALUES ($1, $2, $3, $4, $5)`,
			c.ID, c.Client, c.FraisPortCentimes, c.TotalCentimes, c.PasseeLe)
		if err != nil {
			return err
		}
		for i, l := range c.Lignes {
			_, err := tx.Exec(ctx, `INSERT INTO ligne_commande VALUES ($1, $2, $3, $4, $5)`,
				c.ID, i+1, l.Produit, l.Quantite, l.PrixCentimes)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (b *Boutique) Trouver(ctx context.Context, id string) (commande.Commande, error) {
	var c commande.Commande
	err := b.db.QueryRow(ctx, `SELECT id, client, frais_port_centimes, total_centimes, passee_le
		FROM commande WHERE id = $1`, id).Scan(&c.ID, &c.Client, &c.FraisPortCentimes, &c.TotalCentimes, &c.PasseeLe)
	if errors.Is(err, pgx.ErrNoRows) {
		return commande.Commande{}, commande.ErrIntrouvable
	}
	if err != nil {
		return commande.Commande{}, err
	}
	lignes, err := b.db.Query(ctx, `SELECT produit, quantite, prix_centimes
		FROM ligne_commande WHERE commande_id = $1 ORDER BY numero`, id)
	if err != nil {
		return commande.Commande{}, err
	}
	c.Lignes, err = pgx.CollectRows(lignes, func(r pgx.CollectableRow) (commande.Ligne, error) {
		var l commande.Ligne
		err := r.Scan(&l.Produit, &l.Quantite, &l.PrixCentimes)
		return l, err
	})
	return c, err
}
