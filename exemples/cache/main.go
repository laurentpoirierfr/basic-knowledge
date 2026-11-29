// Démonstration du chapitre III.5 : mettre en cache.
//
//  1. Le taux de succès d'un cache LRU selon sa capacité, sur des lectures
//     tirées selon une loi de Zipf (quelques produits très consultés).
//  2. Une donnée périmée, jusqu'à l'expiration ou jusqu'à l'invalidation.
//  3. La course entre un lecteur et un écrivain, et le remède par version.
//  4. La ruée sur une entrée expirée, et le remède par singleflight.
//
// Le cache est en mémoire, dans le programme ; les mêmes stratégies valent pour
// un cache partagé comme Redis ou Valkey.
package main

import (
	"container/list"
	"context"
	_ "embed"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/singleflight"
)

// schemaSQL crée et remplit la table produit (schema.sql).
//
//go:embed schema.sql
var schemaSQL string

var (
	ctx      = context.Background()
	db       *pgxpool.Pool
	requetes atomic.Int64 // nombre de requêtes envoyées à la base
)

type Produit struct {
	ID, PrixCentimes, Version int
	Libelle                   string
}

// lireBase lit un produit dans la source de vérité. lenteur simule une requête
// coûteuse (section 4).
func lireBase(id int, lenteur time.Duration) Produit {
	requetes.Add(1)
	var p Produit
	err := db.QueryRow(ctx, `SELECT id, libelle, prix_centimes, version, pg_sleep($2)::text
		FROM produit WHERE id = $1`, id, lenteur.Seconds()).Scan(&p.ID, &p.Libelle, &p.PrixCentimes, &p.Version, new(string))
	if err != nil {
		log.Fatal(err)
	}
	return p
}

func modifierPrix(id, centimes int) Produit {
	var p Produit
	err := db.QueryRow(ctx, `UPDATE produit SET prix_centimes = $2, version = version + 1
		WHERE id = $1 RETURNING id, libelle, prix_centimes, version`, id, centimes).
		Scan(&p.ID, &p.Libelle, &p.PrixCentimes, &p.Version)
	if err != nil {
		log.Fatal(err)
	}
	return p
}

// --- Le cache : LRU, durée de vie, horloge injectable -----------------------

type entree struct {
	p      Produit
	expire time.Time
}

type Cache struct {
	mu         sync.Mutex
	capacite   int
	duree      time.Duration
	maintenant func() time.Time
	ordre      *list.List // de la plus récemment utilisée à la plus ancienne
	elements   map[int]*list.Element
}

func NouveauCache(capacite int, duree time.Duration, maintenant func() time.Time) *Cache {
	return &Cache{capacite: capacite, duree: duree, maintenant: maintenant,
		ordre: list.New(), elements: map[int]*list.Element{}}
}

func (c *Cache) Lire(id int) (Produit, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.elements[id]
	if !ok {
		return Produit{}, false
	}
	e := el.Value.(entree)
	if !c.maintenant().Before(e.expire) {
		c.ordre.Remove(el)
		delete(c.elements, id)
		return Produit{}, false
	}
	c.ordre.MoveToFront(el)
	return e.p, true
}

func (c *Cache) Ecrire(p Produit) { c.ecrire(p, false) }

// EcrireSiPlusRecent refuse une version plus ancienne que celle déjà en cache.
func (c *Cache) EcrireSiPlusRecent(p Produit) bool { return c.ecrire(p, true) }

func (c *Cache) ecrire(p Produit, verifierVersion bool) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.capacite == 0 {
		return false
	}
	e := entree{p: p, expire: c.maintenant().Add(c.duree)}
	if el, ok := c.elements[p.ID]; ok {
		if verifierVersion && el.Value.(entree).p.Version >= p.Version {
			return false
		}
		el.Value = e
		c.ordre.MoveToFront(el)
		return true
	}
	c.elements[p.ID] = c.ordre.PushFront(e)
	if c.ordre.Len() > c.capacite { // évincer la moins récemment utilisée
		vieux := c.ordre.Back()
		c.ordre.Remove(vieux)
		delete(c.elements, vieux.Value.(entree).p.ID)
	}
	return true
}

func (c *Cache) Supprimer(id int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.elements[id]; ok {
		c.ordre.Remove(el)
		delete(c.elements, id)
	}
}

// lire applique la stratégie cache-aside : le cache d'abord, la base sinon,
// puis on remplit le cache.
func lire(c *Cache, id int) (Produit, string) {
	if p, ok := c.Lire(id); ok {
		return p, "cache"
	}
	p := lireBase(id, 0)
	c.Ecrire(p)
	return p, "base"
}

func nombreDeRequetes(n int64) string {
	if n == 1 {
		return "1 requête"
	}
	return fmt.Sprintf("%d requêtes", n)
}

func euros(c int) string { return fmt.Sprintf("%d,%02d €", c/100, c%100) }

// --- 1. Capacité et taux de succès ------------------------------------------

func capacite() {
	const lectures = 20_000
	fmt.Printf("%d lectures de fiches produit, 1 000 produits, loi de Zipf (graine fixe)\n", lectures)
	fmt.Println("capacité du cache | succès | requêtes à la base | durée")
	for _, n := range []int{0, 10, 100, 1000} {
		r := rand.New(rand.NewPCG(1, 2))
		zipf := rand.NewZipf(r, 1.1, 1, 999)
		c := NouveauCache(n, time.Hour, time.Now)
		requetes.Store(0)
		succes := 0
		debut := time.Now()
		for range lectures {
			if _, d := lire(c, int(zipf.Uint64())+1); d == "cache" {
				succes++
			}
		}
		duree := time.Since(debut).Round(10 * time.Millisecond)
		fmt.Printf("%17d | %5.1f %% | %18d | environ %v\n",
			n, 100*float64(succes)/lectures, requetes.Load(), duree)
	}
}

// --- 2. Données périmées ----------------------------------------------------

func perime() {
	horloge := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	c := NouveauCache(100, time.Minute, func() time.Time { return horloge })
	afficher := func(quand string) {
		p, d := lire(c, 1)
		fmt.Printf("%-44s : %s (%s)\n", quand, euros(p.PrixCentimes), d)
	}
	afficher("12:00:00 première lecture")
	modifierPrix(1, 4490)
	fmt.Println("12:00:10 le prix passe à 44,90 € en base, sans toucher au cache")
	horloge = horloge.Add(20 * time.Second)
	afficher("12:00:20 lecture, le cache n'a pas expiré")
	horloge = horloge.Add(41 * time.Second)
	afficher("12:01:01 lecture, l'entrée a expiré (1 min)")
	modifierPrix(1, 3990)
	c.Supprimer(1)
	fmt.Println("12:01:05 le prix passe à 39,90 €, et l'écrivain supprime l'entrée")
	horloge = horloge.Add(5 * time.Second)
	afficher("12:01:06 lecture")
}

// --- 3. La course entre un lecteur et un écrivain ---------------------------

// present vérifie que le scénario part bien d'un cache vide.
func present(c *Cache) {
	if _, ok := c.Lire(1); ok {
		log.Fatal("le produit 1 ne devrait pas être en cache")
	}
}

func course() {
	horloge := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	maintenant := func() time.Time { return horloge }

	fmt.Println("Sans version : l'écrivain supprime l'entrée")
	c := NouveauCache(100, time.Hour, maintenant)
	present(c)
	vieux := lireBase(1, 0)
	fmt.Printf("  lecteur A : absent du cache, lit la base : %s, version %d\n", euros(vieux.PrixCentimes), vieux.Version)
	nouveau := modifierPrix(1, 3490)
	c.Supprimer(1)
	fmt.Printf("  écrivain  : prix à %s, version %d, supprime l'entrée\n", euros(nouveau.PrixCentimes), nouveau.Version)
	c.Ecrire(vieux)
	fmt.Println("  lecteur A : écrit ce qu'il a lu dans le cache")
	p, d := lire(c, 1)
	fmt.Printf("  lecture suivante : %s (%s), version %d : PÉRIMÉ jusqu'à l'expiration, dans 1 h\n", euros(p.PrixCentimes), d, p.Version)

	fmt.Println("Avec version : l'écrivain met la nouvelle version en cache")
	c = NouveauCache(100, time.Hour, maintenant)
	present(c)
	vieux = lireBase(1, 0)
	fmt.Printf("  lecteur A : absent du cache, lit la base : %s, version %d\n", euros(vieux.PrixCentimes), vieux.Version)
	nouveau = modifierPrix(1, 2990)
	c.EcrireSiPlusRecent(nouveau)
	fmt.Printf("  écrivain  : prix à %s, version %d, l'écrit dans le cache\n", euros(nouveau.PrixCentimes), nouveau.Version)
	verdict := "REFUSÉE, le cache a plus récent"
	if c.EcrireSiPlusRecent(vieux) {
		verdict = "acceptée"
	}
	fmt.Printf("  lecteur A : tente d'écrire la version %d : %s\n", vieux.Version, verdict)
	p, d = lire(c, 1)
	fmt.Printf("  lecture suivante : %s (%s), version %d\n", euros(p.PrixCentimes), d, p.Version)
}

// --- 4. La ruée -------------------------------------------------------------

func ruee() {
	const lecteurs = 100
	const lenteur = 50 * time.Millisecond
	var groupe singleflight.Group

	for _, protege := range []bool{false, true} {
		c := NouveauCache(100, time.Hour, time.Now)
		requetes.Store(0)
		var depart, fin sync.WaitGroup
		depart.Add(1)
		for range lecteurs {
			fin.Go(func() {
				depart.Wait()
				if _, ok := c.Lire(2); ok {
					return
				}
				if !protege {
					c.Ecrire(lireBase(2, lenteur))
					return
				}
				// Une seule lecture de la base par clé ; les autres attendent son résultat.
				v, _, _ := groupe.Do("produit:2", func() (any, error) {
					p := lireBase(2, lenteur)
					c.Ecrire(p)
					return p, nil
				})
				_ = v.(Produit)
			})
		}
		depart.Done()
		fin.Wait()
		nom := "sans protection  "
		if protege {
			nom = "avec singleflight"
		}
		fmt.Printf("%s : %d lectures simultanées d'une entrée absente → %s à la base\n",
			nom, lecteurs, nombreDeRequetes(requetes.Load()))
	}
}

func main() {
	var err error
	if db, err = pgxpool.New(ctx, os.Getenv("BASE_URL")); err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(ctx, schemaSQL); err != nil {
		log.Fatal(err)
	}

	fmt.Println("=== 1. Taux de succès selon la capacité du cache (LRU)")
	capacite()
	fmt.Println("\n=== 2. Une donnée périmée (durée de vie : 1 min)")
	perime()
	fmt.Println("\n=== 3. La course entre un lecteur et un écrivain")
	course()
	fmt.Println("\n=== 4. La ruée sur une entrée absente (requête de 50 ms)")
	ruee()
}
