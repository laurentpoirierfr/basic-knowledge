// Package depot enregistre les commandes. Trois implémentations du même
// port : PostgreSQL, un faux en mémoire fidèle, et un faux naïf, tel qu'on
// l'écrit souvent en cinq minutes pour un test.
package depot

import (
	"context"
	_ "embed"
	"errors"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Schema crée la table commande (schema.sql).
//
//go:embed schema.sql
var Schema string

var (
	ErrDejaEnregistree = errors.New("commande déjà enregistrée")
	ErrIntrouvable     = errors.New("commande introuvable")
	ErrInvalide        = errors.New("commande invalide")
)

type Commande struct {
	ID, Client    string
	TotalCentimes int
}

type Depot interface {
	Enregistrer(ctx context.Context, c Commande) error
	Trouver(ctx context.Context, id string) (Commande, error)
}

// --- PostgreSQL --------------------------------------------------------------

type Postgres struct{ DB *pgxpool.Pool }

func (p Postgres) Enregistrer(ctx context.Context, c Commande) error {
	_, err := p.DB.Exec(ctx, `INSERT INTO commande VALUES ($1, $2, $3)`, c.ID, c.Client, c.TotalCentimes)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505": // unique_violation
			return ErrDejaEnregistree
		case "23514": // check_violation
			return ErrInvalide
		}
	}
	return err
}

func (p Postgres) Trouver(ctx context.Context, id string) (Commande, error) {
	var c Commande
	err := p.DB.QueryRow(ctx, `SELECT id, client, total_centimes FROM commande WHERE id = $1`, id).
		Scan(&c.ID, &c.Client, &c.TotalCentimes)
	if errors.Is(err, pgx.ErrNoRows) {
		return Commande{}, ErrIntrouvable
	}
	return c, err
}

// --- Le faux fidèle : il reproduit les contraintes de la base ----------------

type Memoire struct {
	mu        sync.Mutex
	commandes map[string]Commande
}

func NouvelleMemoire() *Memoire { return &Memoire{commandes: map[string]Commande{}} }

func (m *Memoire) Enregistrer(_ context.Context, c Commande) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.commandes[c.ID]; ok {
		return ErrDejaEnregistree
	}
	if c.TotalCentimes < 0 {
		return ErrInvalide
	}
	m.commandes[c.ID] = c
	return nil
}

func (m *Memoire) Trouver(_ context.Context, id string) (Commande, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.commandes[id]
	if !ok {
		return Commande{}, ErrIntrouvable
	}
	return c, nil
}

// --- Le faux naïf : une map, et rien d'autre ---------------------------------

type Naif struct{ commandes map[string]Commande }

func NouveauNaif() *Naif { return &Naif{commandes: map[string]Commande{}} }

func (n *Naif) Enregistrer(_ context.Context, c Commande) error {
	n.commandes[c.ID] = c
	return nil
}

func (n *Naif) Trouver(_ context.Context, id string) (Commande, error) {
	return n.commandes[id], nil
}
