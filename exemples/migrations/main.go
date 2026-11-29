// Démonstration du chapitre I.9 : migrations de schéma sans interruption, avec
// golang-migrate.
//
// Les migrations sont des fichiers SQL numérotés (migrations/*.sql), embarqués
// dans le binaire par go:embed et appliqués par golang-migrate, qui tient la
// version du schéma dans la table schema_migrations.
//
//  1. Appliquer les migrations 1 à 4, dont un index construit pendant que
//     l'application écrit : ordinaire, puis CONCURRENTLY.
//  2. La file d'attente des verrous, lock_timeout, une migration en échec qui
//     laisse le schéma « dirty », et comment en sortir.
//  3. Étendre puis contracter : remplacer la colonne montant par
//     total_centimes, avec trois versions de l'application.
//
// Les durées varient d'une exécution à l'autre ; elles sont arrondies.
package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var fichiers embed.FS

var (
	ctx = context.Background()
	db  *pgxpool.Pool
)

func verifier(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func nouveauMigrate(url string) *migrate.Migrate {
	source, err := iofs.New(fichiers, "migrations")
	verifier(err)
	m, err := migrate.NewWithSourceInstance("iofs", source, "pgx5://"+strings.TrimPrefix(url, "postgres://"))
	verifier(err)
	return m
}

func version(m *migrate.Migrate) string {
	v, dirty, err := m.Version()
	if errors.Is(err, migrate.ErrNilVersion) {
		return "aucune"
	}
	verifier(err)
	if dirty {
		return fmt.Sprintf("%d, dirty", v)
	}
	return fmt.Sprintf("%d", v)
}

func secondes(d time.Duration) string {
	if d < 100*time.Millisecond {
		return "moins de 0,1 s"
	}
	return fmt.Sprintf("%.1f s", d.Seconds())
}

// --- L'application qui écrit pendant la migration -----------------------------

// ecrivain insère des commandes en continu jusqu'à l'arrêt, et renvoie la
// plus longue attente d'une insertion.
func ecrivain() (arreter func() time.Duration) {
	fin := make(chan struct{})
	var pire time.Duration
	var wg sync.WaitGroup
	wg.Go(func() {
		for {
			select {
			case <-fin:
				return
			default:
			}
			debut := time.Now()
			_, err := db.Exec(ctx, `INSERT INTO commande (client, montant, statut) VALUES ('ana', 49.90, 'PAYEE')`)
			verifier(err)
			pire = max(pire, time.Since(debut))
			time.Sleep(5 * time.Millisecond)
		}
	})
	return func() time.Duration { close(fin); wg.Wait(); return pire }
}

// --- 1. Appliquer les migrations ----------------------------------------------

func appliquer(m *migrate.Migrate) {
	fmt.Printf("version du schéma avant : %s\n", version(m))
	debut := time.Now()
	verifier(m.Migrate(1))
	fmt.Printf("0001_creer_commande          : %s (un million de lignes)\n", secondes(time.Since(debut)))

	// L'index ordinaire, pour comparer : hors migration, puis supprimé.
	arreter := ecrivain()
	time.Sleep(100 * time.Millisecond)
	debut = time.Now()
	_, err := db.Exec(ctx, `CREATE INDEX commande_client_ordinaire ON commande (client)`)
	verifier(err)
	duree := time.Since(debut)
	pire := arreter()
	fmt.Printf("CREATE INDEX ordinaire       : %s ; plus longue attente d'une écriture : %s\n", secondes(duree), secondes(pire))
	_, err = db.Exec(ctx, `DROP INDEX commande_client_ordinaire`)
	verifier(err)

	arreter = ecrivain()
	time.Sleep(100 * time.Millisecond)
	debut = time.Now()
	verifier(m.Migrate(2))
	duree = time.Since(debut)
	pire = arreter()
	fmt.Printf("0002_index_client            : %s ; plus longue attente d'une écriture : %s\n", secondes(duree), secondes(pire))

	debut = time.Now()
	verifier(m.Migrate(3))
	fmt.Printf("0003_montant_positif         : %s (NOT VALID : aucune ligne relue)\n", secondes(time.Since(debut)))
	debut = time.Now()
	verifier(m.Migrate(4))
	fmt.Printf("0004_valider_montant_positif : %s (le million de lignes relu, écritures permises)\n", secondes(time.Since(debut)))
	fmt.Printf("version du schéma après : %s\n", version(m))
}

// --- 2. Les verrous -----------------------------------------------------------

// transactionLongue ouvre une transaction qui lit la table et la garde
// ouverte : un rapport, une requête d'analyse, une session oubliée.
func transactionLongue() (fermer func()) {
	tx, err := db.Begin(ctx)
	verifier(err)
	_, err = tx.Exec(ctx, `SELECT count(*) FROM commande WHERE statut = 'PAYEE'`)
	verifier(err)
	return func() { verifier(tx.Commit(ctx)) }
}

// insererMesure mesure une seule insertion de l'application.
func insererMesure() time.Duration {
	debut := time.Now()
	_, err := db.Exec(ctx, `INSERT INTO commande (client, montant, statut) VALUES ('bob', 19.90, 'PAYEE')`)
	verifier(err)
	return time.Since(debut)
}

func verrous(m *migrate.Migrate) {
	fmt.Println("une transaction de lecture reste ouverte 1,5 s sur la table commande")

	// Sans lock_timeout : l'ALTER attend le verrou exclusif, et l'insertion,
	// qui arrive après lui, attend derrière lui.
	fermer := transactionLongue()
	var wg sync.WaitGroup
	wg.Go(func() {
		_, err := db.Exec(ctx, `ALTER TABLE commande ADD COLUMN note text`)
		verifier(err)
	})
	time.Sleep(100 * time.Millisecond)
	go func() { time.Sleep(1400 * time.Millisecond); fermer() }()
	attente := insererMesure()
	wg.Wait()
	fmt.Printf("ALTER TABLE sans lock_timeout : une simple insertion attend %s derrière lui\n", secondes(attente))
	_, err := db.Exec(ctx, `ALTER TABLE commande DROP COLUMN note`)
	verifier(err)

	// Avec lock_timeout (dans le fichier de la migration 0005) : la migration
	// renonce après 100 ms, et l'application n'attend pas plus.
	fermer = transactionLongue()
	var errMigration error
	wg.Go(func() { errMigration = m.Migrate(5) })
	time.Sleep(20 * time.Millisecond)
	attente = insererMesure()
	wg.Wait()
	// golang-migrate enveloppe l'erreur de PostgreSQL dans la sienne.
	var errBase database.Error
	var pgErr *pgconn.PgError
	if errors.As(errMigration, &errBase) && errors.As(errBase.OrigErr, &pgErr) {
		fmt.Printf("0005 avec lock_timeout = 100 ms : échec, %s %s ; l'insertion a attendu %s\n", pgErr.Code, pgErr.Message, secondes(attente))
	} else {
		fmt.Printf("0005 : %v\n", errMigration)
	}
	fmt.Printf("version du schéma : %s\n", version(m))

	err = m.Migrate(5)
	fmt.Printf("relancer la migration : %v\n", err)

	fermer()
	fmt.Println("la transaction longue est terminée ; la migration 5 a échoué en entier, rien n'est resté à moitié fait :")
	verifier(m.Force(4))
	fmt.Printf("  m.Force(4) : version du schéma %s\n", version(m))
	verifier(m.Migrate(5))
	fmt.Printf("  m.Migrate(5) : version du schéma %s\n", version(m))
}

// --- 3. Étendre puis contracter ---------------------------------------------

// Trois versions de l'application.
var versions = []struct{ nom, sql string }{
	{"v1 (montant)", `INSERT INTO commande (client, montant, statut) VALUES ('ana', 49.90, 'PAYEE')`},
	{"v2 (les deux)", `INSERT INTO commande (client, montant, total_centimes, statut) VALUES ('ana', 49.90, 4990, 'PAYEE')`},
	{"v3 (total_centimes)", `INSERT INTO commande (client, total_centimes, statut) VALUES ('ana', 4990, 'PAYEE')`},
}

// essayer joue l'insertion d'une version dans une transaction annulée.
func essayer(sql string) string {
	tx, err := db.Begin(ctx)
	verifier(err)
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, sql)
	var pgErr *pgconn.PgError
	switch {
	case err == nil:
		return "ok"
	case errors.As(err, &pgErr) && pgErr.Code == "42703":
		return "ÉCHEC : colonne absente"
	case errors.As(err, &pgErr) && pgErr.Code == "23502":
		return "ÉCHEC : NOT NULL"
	}
	return "ÉCHEC : " + err.Error()
}

func ligneMatrice(m *migrate.Migrate) {
	cases := []string{}
	for _, v := range versions {
		cases = append(cases, fmt.Sprintf("%-24s", essayer(v.sql)))
	}
	fmt.Printf("schéma %-10s | %s\n", version(m), strings.Join(cases, " | "))
}

// rattraper remplit total_centimes par lots de 100 000 lignes, chacun dans
// sa propre courte transaction.
func rattraper() (lots int, lignes int64) {
	var maxID int64
	verifier(db.QueryRow(ctx, `SELECT max(id) FROM commande`).Scan(&maxID))
	for debut := int64(1); debut <= maxID; debut += 100_000 {
		tag, err := db.Exec(ctx, `UPDATE commande SET total_centimes = round(montant * 100)
			WHERE id BETWEEN $1 AND $2 AND total_centimes IS NULL`, debut, debut+99_999)
		verifier(err)
		lots++
		lignes += tag.RowsAffected()
	}
	return lots, lignes
}

func sansTotal() int {
	var n int
	verifier(db.QueryRow(ctx, `SELECT count(*) FROM commande WHERE total_centimes IS NULL`).Scan(&n))
	return n
}

func etendreContracter(m *migrate.Migrate) {
	fmt.Println("quelles versions de l'application peuvent écrire, à chaque version du schéma :")
	fmt.Printf("%-17s | %-24s | %-24s | %s\n", "", versions[0].nom, versions[1].nom, versions[2].nom)
	verifier(m.Migrate(4)) // la migration 0005 défaite par son fichier down
	ligneMatrice(m)
	verifier(m.Migrate(5))
	ligneMatrice(m)

	fmt.Println("\nà la version 5, la v2 est déployée, puis les anciennes lignes sont rattrapées :")
	lots, _ := rattraper()
	fmt.Printf("rattrapage : %d lots de 100 000 lignes, %d sans total_centimes\n", lots, sansTotal())
	_, err := db.Exec(ctx, versions[0].sql)
	verifier(err)
	fmt.Printf("une instance oubliée de la v1 écrit encore une commande : %d ligne sans total_centimes\n", sansTotal())
	_, lignes := rattraper()
	fmt.Printf("le rattrapage, idempotent, est relancé une fois la v1 arrêtée : %d ligne remplie, %d sans total_centimes\n\n", lignes, sansTotal())

	fmt.Printf("%-17s | %-24s | %-24s | %s\n", "", versions[0].nom, versions[1].nom, versions[2].nom)
	verifier(m.Migrate(6))
	ligneMatrice(m)
	verifier(m.Migrate(7))
	ligneMatrice(m)
}

func main() {
	url := os.Getenv("BASE_URL")
	var err error
	db, err = pgxpool.New(ctx, url)
	verifier(err)
	defer db.Close()
	m := nouveauMigrate(url)
	defer m.Close()

	fmt.Println("=== 1. Appliquer les migrations 1 à 4, pendant que l'application écrit")
	appliquer(m)
	fmt.Println("\n=== 2. Les verrous : la file d'attente, lock_timeout, et l'état dirty")
	verrous(m)
	fmt.Println("\n=== 3. Étendre puis contracter : remplacer montant par total_centimes")
	etendreContracter(m)

	var colonnes []string
	lignes, err := db.Query(ctx, `SELECT column_name FROM information_schema.columns
		WHERE table_name = 'commande' ORDER BY ordinal_position`)
	verifier(err)
	colonnes, err = pgx.CollectRows(lignes, pgx.RowTo[string])
	verifier(err)
	fmt.Printf("\ncolonnes de commande à la version %s : %s\n", version(m), strings.Join(colonnes, ", "))
}
