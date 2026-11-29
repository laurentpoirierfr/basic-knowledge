// Démonstration du chapitre III.2 : saga plutôt que transaction distribuée.
//
// Une commande touche quatre services : commande, stock, paiement, livraison.
// Chacun a son schéma, et n'écrit que dans le sien, par ses propres
// transactions locales : en production, ce seraient quatre bases.
//
// Le programme montre d'abord ce que bloque une validation à deux phases
// (PREPARE TRANSACTION) quand le coordinateur disparaît, puis déroule une saga
// orchestrée : chaque étape est une transaction locale, chaque étape validée a
// sa compensation, et l'état de la saga est enregistré après chaque pas pour
// pouvoir reprendre après une panne.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ctx = context.Background()
	db  *pgxpool.Pool
)

const schema = `
CREATE SCHEMA commande;
CREATE TABLE commande.commande (id text PRIMARY KEY, client text NOT NULL,
  produit text NOT NULL, quantite int NOT NULL, statut text NOT NULL);

CREATE SCHEMA stock;
CREATE TABLE stock.article (produit text PRIMARY KEY, disponible int NOT NULL CHECK (disponible >= 0));
CREATE TABLE stock.reservation (cle text PRIMARY KEY, produit text NOT NULL,
  quantite int NOT NULL, liberee boolean NOT NULL DEFAULT false);
INSERT INTO stock.article VALUES ('clavier', 5), ('casque', 10), ('ecran', 0), ('souris', 1);

CREATE SCHEMA paiement;
CREATE TABLE paiement.operation (n bigserial PRIMARY KEY, cle text UNIQUE NOT NULL,
  commande text NOT NULL, type text NOT NULL, montant_centimes int NOT NULL);

CREATE SCHEMA livraison;
CREATE TABLE livraison.creneau (cle text PRIMARY KEY, commande text NOT NULL);

CREATE SCHEMA saga;
CREATE TABLE saga.saga (id text PRIMARY KEY, client text NOT NULL, produit text NOT NULL,
  quantite int NOT NULL, montant_centimes int NOT NULL, carte text NOT NULL, adresse text NOT NULL,
  etape int NOT NULL, statut text NOT NULL);`

// Saga est l'état enregistré d'une saga : ses paramètres, l'étape en cours et
// son statut (EN_COURS, COMPENSATION, TERMINEE ou ANNULEE).
type Saga struct {
	ID, Client, Produit, Carte, Adresse string
	Quantite, MontantCentimes, Etape    int
	Statut                              string
}

// refus est un refus métier : la saga ne peut pas aboutir, il faut compenser.
// Toute autre erreur est technique : on réessaie.
type refus struct{ raison string }

func (r refus) Error() string { return r.raison }

type etape struct {
	nom, nomCompensation string
	agir, compenser      func(Saga) error
}

var etapes = []etape{
	{"créer la commande", "annuler la commande", creerCommande, annulerCommande},
	{"réserver le stock", "libérer le stock", reserverStock, libererStock},
	{"débiter la carte", "rembourser", debiter, rembourser},
	{"réserver la livraison", "annuler la livraison", reserverLivraison, annulerLivraison},
	{"confirmer la commande", "", confirmerCommande, nil},
}

// --- Service commande -------------------------------------------------------

func creerCommande(s Saga) error {
	_, err := db.Exec(ctx, `INSERT INTO commande.commande VALUES ($1, $2, $3, $4, 'EN_ATTENTE')
		ON CONFLICT (id) DO NOTHING`, s.ID, s.Client, s.Produit, s.Quantite)
	return err
}

func annulerCommande(s Saga) error {
	_, err := db.Exec(ctx, `UPDATE commande.commande SET statut = 'ANNULEE' WHERE id = $1`, s.ID)
	return err
}

func confirmerCommande(s Saga) error {
	_, err := db.Exec(ctx, `UPDATE commande.commande SET statut = 'CONFIRMEE' WHERE id = $1`, s.ID)
	return err
}

// --- Service stock ----------------------------------------------------------

// reserverStock est idempotente : la réservation porte la clé de la saga, et
// un rejeu trouve la réservation déjà faite sans toucher au stock.
func reserverStock(s Saga) error {
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `INSERT INTO stock.reservation (cle, produit, quantite)
			VALUES ($1, $2, $3) ON CONFLICT (cle) DO NOTHING`, s.ID, s.Produit, s.Quantite)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		tag, err = tx.Exec(ctx, `UPDATE stock.article SET disponible = disponible - $2
			WHERE produit = $1 AND disponible >= $2`, s.Produit, s.Quantite)
		if err == nil && tag.RowsAffected() == 0 {
			return refus{"rupture de stock"} // la transaction est annulée
		}
		return err
	})
}

// stockIndisponible simule une panne passagère du service stock.
var stockIndisponible int

func libererStock(s Saga) error {
	if stockIndisponible > 0 {
		stockIndisponible--
		return errors.New("service stock indisponible")
	}
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		var produit string
		var quantite int
		err := tx.QueryRow(ctx, `UPDATE stock.reservation SET liberee = true
			WHERE cle = $1 AND NOT liberee RETURNING produit, quantite`, s.ID).Scan(&produit, &quantite)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // déjà libérée, ou jamais réservée
		}
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE stock.article SET disponible = disponible + $2 WHERE produit = $1`,
			produit, quantite)
		return err
	})
}

// --- Service paiement -------------------------------------------------------

func debiter(s Saga) error {
	if s.Carte == "refusée" {
		return refus{"carte refusée"}
	}
	_, err := db.Exec(ctx, `INSERT INTO paiement.operation (cle, commande, type, montant_centimes)
		VALUES ($1, $2, 'DEBIT', $3) ON CONFLICT (cle) DO NOTHING`, s.ID+"/debit", s.ID, s.MontantCentimes)
	return err
}

// rembourser n'efface pas le débit : elle ajoute une opération inverse.
func rembourser(s Saga) error {
	_, err := db.Exec(ctx, `INSERT INTO paiement.operation (cle, commande, type, montant_centimes)
		VALUES ($1, $2, 'REMBOURSEMENT', $3) ON CONFLICT (cle) DO NOTHING`,
		s.ID+"/remboursement", s.ID, s.MontantCentimes)
	return err
}

// --- Service livraison ------------------------------------------------------

func reserverLivraison(s Saga) error {
	if s.Adresse == "hors zone" {
		return refus{"adresse hors zone de livraison"}
	}
	_, err := db.Exec(ctx, `INSERT INTO livraison.creneau VALUES ($1, $1) ON CONFLICT (cle) DO NOTHING`, s.ID)
	return err
}

func annulerLivraison(s Saga) error {
	_, err := db.Exec(ctx, `DELETE FROM livraison.creneau WHERE cle = $1`, s.ID)
	return err
}

// --- L'orchestrateur --------------------------------------------------------

func demarrer(s Saga) {
	_, err := db.Exec(ctx, `INSERT INTO saga.saga VALUES ($1, $2, $3, $4, $5, $6, $7, 0, 'EN_COURS')`,
		s.ID, s.Client, s.Produit, s.Quantite, s.MontantCentimes, s.Carte, s.Adresse)
	if err != nil {
		log.Fatal(err)
	}
}

func charger(id string) Saga {
	var s Saga
	err := db.QueryRow(ctx, `SELECT id, client, produit, quantite, montant_centimes, carte, adresse,
		etape, statut FROM saga.saga WHERE id = $1`, id).Scan(&s.ID, &s.Client, &s.Produit,
		&s.Quantite, &s.MontantCentimes, &s.Carte, &s.Adresse, &s.Etape, &s.Statut)
	if err != nil {
		log.Fatal(err)
	}
	return s
}

func enregistrer(id string, etape int, statut string) {
	if _, err := db.Exec(ctx, `UPDATE saga.saga SET etape = $2, statut = $3 WHERE id = $1`,
		id, etape, statut); err != nil {
		log.Fatal(err)
	}
}

type orchestrateur struct {
	prefixe    string
	panneApres int             // tombe juste après cette étape, avant d'enregistrer ; -1 : jamais
	apres      func(etape int) // appelé après chaque étape réussie
}

var errPanne = errors.New("l'orchestrateur est tombé")

// executer reprend la saga là où son état enregistré l'a laissée.
func (o orchestrateur) executer(id string) error {
	for {
		s := charger(id)
		switch s.Statut {
		case "TERMINEE", "ANNULEE":
			fmt.Printf("%ssaga %s : %s\n", o.prefixe, s.ID, s.Statut)
			return nil

		case "EN_COURS":
			if s.Etape == len(etapes) {
				enregistrer(id, s.Etape, "TERMINEE")
				continue
			}
			e := etapes[s.Etape]
			err := e.agir(s)
			var r refus
			switch {
			case errors.As(err, &r):
				fmt.Printf("%s%d. %s : REFUS, %s\n", o.prefixe, s.Etape+1, e.nom, r.raison)
				enregistrer(id, s.Etape-1, "COMPENSATION")
			case err != nil:
				return err
			default:
				fmt.Printf("%s%d. %s : fait\n", o.prefixe, s.Etape+1, e.nom)
				if o.apres != nil {
					o.apres(s.Etape)
				}
				if s.Etape == o.panneApres {
					fmt.Printf("%s   l'orchestrateur tombe avant d'enregistrer sa progression\n", o.prefixe)
					return errPanne
				}
				enregistrer(id, s.Etape+1, "EN_COURS")
			}

		case "COMPENSATION":
			if s.Etape < 0 {
				enregistrer(id, -1, "ANNULEE")
				continue
			}
			e := etapes[s.Etape]
			// Une compensation ne renonce jamais : on réessaie jusqu'au succès.
			for essai := 1; e.compenser != nil; essai++ {
				err := e.compenser(s)
				if err == nil {
					fmt.Printf("%s   compenser %d : %s, fait\n", o.prefixe, s.Etape+1, e.nomCompensation)
					break
				}
				fmt.Printf("%s   compenser %d : %s, échec (%v), essai %d\n",
					o.prefixe, s.Etape+1, e.nomCompensation, err, essai)
				time.Sleep(time.Duration(essai) * 10 * time.Millisecond)
			}
			enregistrer(id, s.Etape-1, "COMPENSATION")
		}
	}
}

// --- Affichage --------------------------------------------------------------

func euros(c int) string { return fmt.Sprintf("%d,%02d €", c/100, c%100) }

func disponible(produit string) int {
	var n int
	if err := db.QueryRow(ctx, `SELECT disponible FROM stock.article WHERE produit = $1`, produit).Scan(&n); err != nil {
		log.Fatal(err)
	}
	return n
}

func bilan(s Saga) {
	var statut string
	if err := db.QueryRow(ctx, `SELECT statut FROM commande.commande WHERE id = $1`, s.ID).Scan(&statut); err != nil {
		statut = "aucune"
	}
	ops, err := db.Query(ctx, `SELECT type, montant_centimes FROM paiement.operation WHERE commande = $1 ORDER BY n`, s.ID)
	if err != nil {
		log.Fatal(err)
	}
	paiement := ""
	for ops.Next() {
		var t string
		var m int
		if err := ops.Scan(&t, &m); err != nil {
			log.Fatal(err)
		}
		if paiement != "" {
			paiement += ", "
		}
		paiement += t + " " + euros(m)
	}
	if paiement == "" {
		paiement = "aucun"
	}
	fmt.Printf("bilan : commande %s %s · %s disponible %d · paiement : %s\n",
		s.ID, statut, s.Produit, disponible(s.Produit), paiement)
}

func saga(id, client, produit, carte, adresse string) Saga {
	s := Saga{ID: id, Client: client, Produit: produit, Quantite: 1, MontantCentimes: 4990,
		Carte: carte, Adresse: adresse}
	demarrer(s)
	return s
}

var normal = orchestrateur{prefixe: "", panneApres: -1}

// --- La validation à deux phases --------------------------------------------

func deuxPhases(url string) {
	coord, err := pgx.Connect(ctx, url)
	if err != nil {
		log.Fatal(err)
	}
	for _, q := range []string{
		`BEGIN`,
		`UPDATE stock.article SET disponible = disponible - 1 WHERE produit = 'clavier'`,
		`PREPARE TRANSACTION 'commande-c0'`,
	} {
		if _, err := coord.Exec(ctx, q); err != nil {
			log.Fatal(err)
		}
	}
	fmt.Println("phase 1 : le stock vote oui (PREPARE TRANSACTION 'commande-c0') et garde son verrou")
	coord.Close(ctx)
	fmt.Println("le coordinateur tombe avant la phase 2 : ni COMMIT ni ROLLBACK")

	var gid string
	if err := db.QueryRow(ctx, `SELECT gid FROM pg_prepared_xacts`).Scan(&gid); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("pg_prepared_xacts : %s toujours préparée, sa connexion est fermée\n", gid)

	acheter := func() error {
		return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `SET LOCAL lock_timeout = '1s'`); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `UPDATE stock.article SET disponible = disponible - 1 WHERE produit = 'clavier'`)
			return err
		})
	}
	var pgErr *pgconn.PgError
	if err := acheter(); errors.As(err, &pgErr) {
		fmt.Printf("une autre commande de clavier attend 1 s le verrou, puis échoue : %s %s\n", pgErr.Code, pgErr.Message)
	}
	if _, err := db.Exec(ctx, `COMMIT PREPARED 'commande-c0'`); err != nil {
		log.Fatal(err)
	}
	fmt.Println("un administrateur tranche à la main : COMMIT PREPARED 'commande-c0'")
	if err := acheter(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("la commande suivante passe : clavier disponible %d\n", disponible("clavier"))
}

func main() {
	url := os.Getenv("BASE_URL")
	var err error
	if db, err = pgxpool.New(ctx, url); err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(ctx, schema); err != nil {
		log.Fatal(err)
	}

	fmt.Println("=== 1. Transaction distribuée : le coordinateur disparaît entre les deux phases")
	deuxPhases(url)

	fmt.Println("\n=== 2. Saga réussie")
	s := saga("c1", "Ana", "casque", "valide", "Lyon")
	normal.executer(s.ID)
	bilan(s)

	fmt.Println("\n=== 3. Carte refusée")
	s = saga("c2", "Ana", "casque", "refusée", "Lyon")
	normal.executer(s.ID)
	bilan(s)

	fmt.Println("\n=== 4. Rupture de stock")
	s = saga("c3", "Ana", "ecran", "valide", "Lyon")
	normal.executer(s.ID)
	bilan(s)

	fmt.Println("\n=== 5. Adresse hors zone : toute la chaîne de compensation")
	s = saga("c4", "Ana", "casque", "valide", "hors zone")
	normal.executer(s.ID)
	bilan(s)

	fmt.Println("\n=== 6. L'orchestrateur tombe après le débit, un autre reprend la saga")
	s = saga("c5", "Ana", "casque", "valide", "Lyon")
	if err := (orchestrateur{panneApres: 2}).executer(s.ID); errors.Is(err, errPanne) {
		r := charger(s.ID)
		fmt.Printf("état enregistré : étape %d (%s), %s ; reprise\n", r.Etape+1, etapes[r.Etape].nom, r.Statut)
	}
	normal.executer(s.ID)
	bilan(s)

	fmt.Println("\n=== 7. Une compensation échoue deux fois, puis réussit")
	stockIndisponible = 2
	s = saga("c6", "Ana", "casque", "refusée", "Lyon")
	normal.executer(s.ID)
	bilan(s)

	fmt.Println("\n=== 8. Pas d'isolation : Bob voit le stock réservé par une saga qui sera annulée")
	fmt.Printf("souris disponible : %d\n", disponible("souris"))
	s = saga("c7", "Ana", "souris", "refusée", "Lyon")
	ana := orchestrateur{panneApres: -1, apres: func(e int) {
		if e != 1 {
			return
		}
		fmt.Printf("   pendant ce temps, Bob voit souris disponible %d et commande :\n", disponible("souris"))
		b := saga("c8", "Bob", "souris", "valide", "Lille")
		orchestrateur{prefixe: "   | ", panneApres: -1}.executer(b.ID)
	}}
	ana.executer(s.ID)
	bilan(s)
	bilan(Saga{ID: "c8", Produit: "souris"})
}
