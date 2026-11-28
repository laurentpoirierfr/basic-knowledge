// Démonstration du chapitre 6 : double écriture contre pattern outbox.
//
// Le programme passe N commandes de deux façons :
//
//   - double écriture : la commande est validée en base, puis l'événement
//     est publié sur le courtier ;
//   - outbox : la commande et l'événement sont validés dans la même
//     transaction, puis un relais publie les événements en attente.
//
// Le courtier est simulé en mémoire. Il échoue parfois (erreur réseau),
// perd parfois son accusé de réception (message livré, mais l'émetteur
// reçoit une erreur), et le processus « tombe » parfois au mauvais moment.
// Un consommateur applique ensuite chaque message, avec déduplication.
// Le tirage aléatoire a une graine fixe : chaque exécution donne les mêmes
// chiffres.
//
//	DATABASE_URL=postgres://postgres:demo@localhost:55432/postgres go run .
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	nbCommandes  = 1000
	pEchec       = 0.03 // le courtier refuse le message
	pAccusePerdu = 0.02 // le message est livré, mais l'émetteur reçoit une erreur
	pPanne       = 0.02 // le processus s'arrête au pire moment
)

// Message est ce que le courtier transporte.
type Message struct {
	ID        string // identifiant de l'événement, sert à dédupliquer
	Commande  int64
	Evenement string
}

// Courtier simule un courtier de messages peu fiable.
type Courtier struct {
	alea  *rand.Rand
	recus []Message
}

var errReseau = errors.New("courtier : délai dépassé")

func (c *Courtier) Publier(m Message) error {
	switch r := c.alea.Float64(); {
	case r < pEchec:
		return errReseau // rien n'est livré
	case r < pEchec+pAccusePerdu:
		c.recus = append(c.recus, m)
		return errReseau // livré, mais l'émetteur ne le sait pas
	default:
		c.recus = append(c.recus, m)
		return nil
	}
}

func main() {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if err := schema(ctx, pool); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%d commandes, échec du courtier %.0f %%, accusé perdu %.0f %%, panne %.0f %%\n\n",
		nbCommandes, pEchec*100, pAccusePerdu*100, pPanne*100)
	fmt.Printf("%-17s %9s %15s %9s %16s %7s\n",
		"mode", "commandes", "messages reçus", "doublons", "effets appliqués", "perdus")

	for _, mode := range []string{"double écriture", "outbox"} {
		if err := reinitialiser(ctx, pool); err != nil {
			log.Fatal(err)
		}
		courtier := &Courtier{alea: rand.New(rand.NewPCG(42, 1))}
		panne := rand.New(rand.NewPCG(7, 1))

		switch mode {
		case "double écriture":
			err = doubleEcriture(ctx, pool, courtier, panne)
		case "outbox":
			err = outbox(ctx, pool, courtier, panne)
		}
		if err != nil {
			log.Fatal(err)
		}

		effets, err := consommer(ctx, pool, courtier.recus)
		if err != nil {
			log.Fatal(err)
		}
		distincts := map[string]bool{}
		for _, m := range courtier.recus {
			distincts[m.ID] = true
		}
		fmt.Printf("%-17s %9d %15d %9d %16d %7d\n", mode, nbCommandes, len(courtier.recus),
			len(courtier.recus)-len(distincts), effets, nbCommandes-len(distincts))
	}
}

// doubleEcriture valide la commande, puis publie l'événement.
func doubleEcriture(ctx context.Context, pool *pgxpool.Pool, c *Courtier, panne *rand.Rand) error {
	for i := 0; i < nbCommandes; i++ {
		var id int64
		err := pool.QueryRow(ctx,
			`INSERT INTO commande (montant) VALUES (39.90) RETURNING id`).Scan(&id)
		if err != nil {
			return err
		}
		// La commande est validée. Si le processus tombe ici, l'événement n'existera jamais.
		if panne.Float64() < pPanne {
			continue
		}
		if err := c.Publier(Message{ID: fmt.Sprintf("evt-%d", id), Commande: id, Evenement: "CommandePayee"}); err != nil {
			// Que faire ? Rejouer sans fin bloque la requête ; abandonner perd l'événement.
			continue
		}
	}
	return nil
}

// outbox enregistre la commande et l'événement dans la même transaction,
// puis un relais publie les événements en attente.
func outbox(ctx context.Context, pool *pgxpool.Pool, c *Courtier, panne *rand.Rand) error {
	for i := 0; i < nbCommandes; i++ {
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			var id int64
			if err := tx.QueryRow(ctx,
				`INSERT INTO commande (montant) VALUES (39.90) RETURNING id`).Scan(&id); err != nil {
				return err
			}
			_, err := tx.Exec(ctx,
				`INSERT INTO evenement_sortant (agregat_id, type, charge)
				 VALUES ($1, 'CommandePayee', jsonb_build_object('commande', $1::bigint))`, id)
			return err
		})
		if err != nil {
			return err
		}
	}
	// Le relais tourne jusqu'à ce que tout soit publié.
	for {
		restants, err := relayer(ctx, pool, c, panne)
		if err != nil {
			return err
		}
		if restants == 0 {
			return nil
		}
	}
}

var errPanne = errors.New("panne simulée du relais")

// relayer publie un lot d'événements en attente et renvoie le nombre d'événements
// qui restaient à publier au début du lot.
func relayer(ctx context.Context, pool *pgxpool.Pool, c *Courtier, panne *rand.Rand) (int, error) {
	n := 0
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id::text, agregat_id FROM evenement_sortant
			WHERE publie_le IS NULL
			ORDER BY id
			LIMIT 50
			FOR UPDATE SKIP LOCKED`)
		if err != nil {
			return err
		}
		lot, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Message, error) {
			var m Message
			err := r.Scan(&m.ID, &m.Commande)
			m.Evenement = "CommandePayee"
			return m, err
		})
		if err != nil {
			return err
		}
		n = len(lot)
		for _, m := range lot {
			if err := c.Publier(m); err != nil {
				continue // reste en attente, sera republié au prochain lot
			}
			if _, err := tx.Exec(ctx,
				`UPDATE evenement_sortant SET publie_le = now() WHERE id = $1::uuid`, m.ID); err != nil {
				return err
			}
			// Publié, mais pas encore marqué comme tel : une panne ici annule le marquage.
			if panne.Float64() < pPanne {
				return errPanne
			}
		}
		return nil
	})
	if errors.Is(err, errPanne) {
		return n, nil // le relais redémarre ; les événements du lot seront republiés
	}
	return n, err
}

// consommer applique chaque message reçu, en ignorant ceux déjà traités.
func consommer(ctx context.Context, pool *pgxpool.Pool, recus []Message) (int, error) {
	for _, m := range recus {
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			tag, err := tx.Exec(ctx,
				`INSERT INTO message_traite (message_id) VALUES ($1) ON CONFLICT DO NOTHING`, m.ID)
			if err != nil || tag.RowsAffected() == 0 {
				return err // déjà traité : on ne refait rien
			}
			_, err = tx.Exec(ctx, `INSERT INTO email_confirmation (commande_id) VALUES ($1)`, m.Commande)
			return err
		})
		if err != nil {
			return 0, err
		}
	}
	var effets int
	err := pool.QueryRow(ctx, `SELECT count(*) FROM email_confirmation`).Scan(&effets)
	return effets, err
}

func schema(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		DROP TABLE IF EXISTS commande, evenement_sortant, message_traite, email_confirmation;

		CREATE TABLE commande (
		  id       bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		  montant  numeric(10,2) NOT NULL
		);

		CREATE TABLE evenement_sortant (
		  id          uuid PRIMARY KEY DEFAULT uuidv7(),  -- ordonné dans le temps
		  agregat_id  bigint      NOT NULL,
		  type        text        NOT NULL,
		  charge      jsonb       NOT NULL,
		  cree_le     timestamptz NOT NULL DEFAULT now(),
		  publie_le   timestamptz
		);
		CREATE INDEX evenement_sortant_en_attente ON evenement_sortant (id) WHERE publie_le IS NULL;

		-- Côté consommateur
		CREATE TABLE message_traite (message_id text PRIMARY KEY);
		CREATE TABLE email_confirmation (commande_id bigint NOT NULL);`)
	return err
}

func reinitialiser(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `TRUNCATE commande, evenement_sortant, message_traite, email_confirmation RESTART IDENTITY`)
	return err
}
