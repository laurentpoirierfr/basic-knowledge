package depot

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// suite est jouée contre chaque implémentation du dépôt : c'est le contrat du
// port. Un faux qui ne la passe pas ment aux tests qui l'utilisent.
func suite(t *testing.T, nouveau func(t *testing.T) Depot) {
	ctx := context.Background()
	ana := Commande{ID: "c1", Client: "ana", TotalCentimes: 4990}

	t.Run("enregistrer puis trouver", func(t *testing.T) {
		d := nouveau(t)
		if err := d.Enregistrer(ctx, ana); err != nil {
			t.Fatal(err)
		}
		if c, err := d.Trouver(ctx, "c1"); err != nil || c != ana {
			t.Errorf("trouvé %+v, %v", c, err)
		}
	})
	t.Run("une commande absente est introuvable", func(t *testing.T) {
		if _, err := nouveau(t).Trouver(ctx, "c9"); !errors.Is(err, ErrIntrouvable) {
			t.Errorf("erreur %v, attendu ErrIntrouvable", err)
		}
	})
	t.Run("un rejeu est refusé et ne remplace rien", func(t *testing.T) {
		d := nouveau(t)
		d.Enregistrer(ctx, ana)
		err := d.Enregistrer(ctx, Commande{ID: "c1", Client: "bob", TotalCentimes: 10})
		if !errors.Is(err, ErrDejaEnregistree) {
			t.Errorf("erreur %v, attendu ErrDejaEnregistree", err)
		}
		if c, _ := d.Trouver(ctx, "c1"); c.Client != "ana" {
			t.Errorf("la commande d'ana a été remplacée par celle de %s", c.Client)
		}
	})
	t.Run("un total négatif est refusé", func(t *testing.T) {
		err := nouveau(t).Enregistrer(ctx, Commande{ID: "c2", Client: "ana", TotalCentimes: -100})
		if !errors.Is(err, ErrInvalide) {
			t.Errorf("erreur %v, attendu ErrInvalide", err)
		}
	})
}

func TestMemoire(t *testing.T) {
	suite(t, func(*testing.T) Depot { return NouvelleMemoire() })
}

func TestNaif(t *testing.T) {
	if os.Getenv("FAUX_NAIF") == "" {
		t.Skip("le faux naïf ne passe pas la suite : FAUX_NAIF=1 pour le voir échouer")
	}
	suite(t, func(*testing.T) Depot { return NouveauNaif() })
}

// TestPostgres démarre un vrai PostgreSQL 18 dans un conteneur jetable.
func TestPostgres(t *testing.T) {
	if testing.Short() {
		t.Skip("test d'intégration : lancé sans -short")
	}
	ctx := context.Background()
	ctr, err := postgres.Run(ctx, "docker.io/library/postgres:18",
		postgres.WithDatabase("boutique"), postgres.WithUsername("test"), postgres.WithPassword("test"),
		postgres.BasicWaitStrategies(),
		testcontainers.WithLabels(map[string]string{"basic-knowledge": "tests"}))
	t.Cleanup(func() {
		// Avec podman sans privilèges, l'arrêt du réseau du conteneur peut être
		// refusé : on le signale sans faire échouer le test ; demo.sh supprime
		// ensuite les conteneurs portant l'étiquette basic-knowledge=tests.
		if err := testcontainers.TerminateContainer(ctr); err != nil {
			t.Logf("arrêt du conteneur : %v", err)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	url, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if _, err := db.Exec(ctx, Schema); err != nil {
		t.Fatal(err)
	}
	suite(t, func(t *testing.T) Depot {
		if _, err := db.Exec(ctx, `TRUNCATE commande`); err != nil {
			t.Fatal(err)
		}
		return Postgres{DB: db}
	})
}
