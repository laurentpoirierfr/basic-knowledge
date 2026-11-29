// Démonstration du chapitre III.1 : la cohérence à terme d'un réplica.
//
// demo.sh démarre un primaire PostgreSQL 18 et un réplica qui applique le
// journal du primaire avec 2 s de retard (recovery_min_apply_delay). Le
// programme passe des commandes sur le primaire et les relit de plusieurs
// façons : sur le réplica, en alternant entre les deux, sur le primaire, et sur
// le réplica après avoir attendu la position de l'écriture dans le journal.
//
// Les durées affichées sont arrondies au dixième de seconde : elles varient de
// quelques millisecondes d'une exécution à l'autre.
package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// schemaSQL crée la table commande sur le primaire (schema.sql).
//
//go:embed schema.sql
var schemaSQL string

var ctx = context.Background()

func connecter(variable string) *pgxpool.Pool {
	pool, err := pgxpool.New(ctx, os.Getenv(variable))
	if err != nil {
		log.Fatal(err)
	}
	return pool
}

// passer enregistre une commande sur le primaire et renvoie la position de son
// COMMIT dans le journal (LSN) : le jeton de cohérence.
func passer(primaire *pgxpool.Pool, id string) (lsn string) {
	err := pgx.BeginFunc(ctx, primaire, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO commande (id, statut) VALUES ($1, 'PAYEE')`, id)
		return err
	})
	if err != nil {
		log.Fatal(err)
	}
	if err := primaire.QueryRow(ctx, `SELECT pg_current_wal_lsn()::text`).Scan(&lsn); err != nil {
		log.Fatal(err)
	}
	return lsn
}

// existe dit si la commande est visible sur cette base.
func existe(base *pgxpool.Pool, id string) bool {
	var x string
	err := base.QueryRow(ctx, `SELECT id FROM commande WHERE id = $1`, id).Scan(&x)
	if errors.Is(err, pgx.ErrNoRows) {
		return false
	}
	if err != nil {
		log.Fatal(err)
	}
	return true
}

// attendreLSN attend que le réplica ait appliqué le journal jusqu'à lsn.
func attendreLSN(replica *pgxpool.Pool, lsn string) time.Duration {
	debut := time.Now()
	for {
		var applique bool
		err := replica.QueryRow(ctx,
			`SELECT pg_last_wal_replay_lsn() >= $1::pg_lsn`, lsn).Scan(&applique)
		if err != nil {
			log.Fatal(err)
		}
		if applique {
			return time.Since(debut)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func arrondi(d time.Duration) string { return fmt.Sprintf("%.1f s", d.Seconds()) }

func vu(b bool) string {
	if b {
		return "visible"
	}
	return "ABSENTE"
}

func main() {
	primaire, replica := connecter("PRIMAIRE_URL"), connecter("REPLICA_URL")
	defer primaire.Close()
	defer replica.Close()

	if _, err := primaire.Exec(ctx, schemaSQL); err != nil {
		log.Fatal(err)
	}
	// Le réplica reçoit la création de la table, avec son retard.
	attendreLSN(replica, passer(primaire, "c0"))

	fmt.Println("Primaire et réplica PostgreSQL 18 ; le réplica applique le journal avec 2 s de retard.")

	fmt.Println("\n=== 1. Ana paie, puis la page « Mes commandes » lit sur le réplica")
	passer(primaire, "c1")
	debut := time.Now()
	fmt.Printf("juste après le paiement : commande c1 %s sur le réplica\n", vu(existe(replica, "c1")))
	for !existe(replica, "c1") {
		time.Sleep(50 * time.Millisecond)
	}
	fmt.Printf("elle apparaît après environ %s\n", arrondi(time.Since(debut)))

	fmt.Println("\n=== 2. Un répartiteur alterne entre le primaire et le réplica")
	passer(primaire, "c2")
	for i := range 4 {
		base, nom := primaire, "primaire"
		if i%2 == 1 {
			base, nom = replica, "réplica "
		}
		fmt.Printf("lecture %d sur le %s : commande c2 %s\n", i+1, nom, vu(existe(base, "c2")))
	}

	fmt.Println("\n=== 3. Remède : relire sur le primaire après une écriture")
	passer(primaire, "c3")
	fmt.Printf("juste après le paiement : commande c3 %s sur le primaire\n", vu(existe(primaire, "c3")))

	fmt.Println("\n=== 4. Remède : attendre sur le réplica la position de l'écriture (LSN)")
	lsn := passer(primaire, "c4")
	fmt.Printf("le paiement renvoie le jeton LSN %s\n", lsn)
	attente := attendreLSN(replica, lsn)
	fmt.Printf("le réplica atteint ce LSN après environ %s : commande c4 %s\n", arrondi(attente), vu(existe(replica, "c4")))

	fmt.Println("\n=== 5. Mesurer le retard depuis le primaire")
	var etat, retard string
	err := primaire.QueryRow(ctx, `
		SELECT state, coalesce(justify_interval(date_trunc('second', replay_lag))::text, 'aucun')
		FROM pg_stat_replication`).Scan(&etat, &retard)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("pg_stat_replication : état %s, retard d'application %s\n", etat, retard)
}
