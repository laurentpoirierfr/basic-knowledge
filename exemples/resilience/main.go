// Démonstration du chapitre III.8 : résilience.
//
//  1. Un service lent, appelé sans et avec délai d'attente.
//  2. Des nouvelles tentatives sur un service qui échoue 30 % du temps.
//  3. La tempête : trois couches qui réessaient chacune.
//  4. Un coupe-circuit pendant une panne d'une seconde (temps simulé).
//  5. Une limitation de débit par seau à jetons (temps simulé).
//
// Les parties 1 à 3 font de vrais appels HTTP en local ; les parties 4 et 5
// avancent une horloge simulée, pour des résultats identiques à chaque fois.
package main

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/time/rate"
)

// --- 1. Délais d'attente -----------------------------------------------------

func delais() {
	lent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(time.Second): // le service de paiement est lent
		case <-r.Context().Done(): // l'appelant a abandonné : inutile de continuer
		}
	}))
	defer lent.Close()

	for _, delai := range []time.Duration{0, 100 * time.Millisecond} {
		var wg sync.WaitGroup
		var total atomic.Int64
		var echecs atomic.Int32
		for range 20 {
			wg.Go(func() {
				ctx := context.Background()
				if delai > 0 {
					var annuler context.CancelFunc
					ctx, annuler = context.WithTimeout(ctx, delai)
					defer annuler()
				}
				debut := time.Now()
				req, _ := http.NewRequestWithContext(ctx, "POST", lent.URL, nil)
				rep, err := http.DefaultClient.Do(req)
				if err != nil {
					echecs.Add(1)
				} else {
					rep.Body.Close()
				}
				total.Add(int64(time.Since(debut)))
			})
		}
		wg.Wait()
		nom := "sans délai d'attente     "
		if delai > 0 {
			nom = "délai d'attente de 100 ms"
		}
		moyenne := time.Duration(total.Load() / 20)
		fmt.Printf("%s : 20 commandes, durée moyenne environ %.1f s, %d abandonnées\n",
			nom, moyenne.Seconds(), echecs.Load())
	}
}

// --- 2. Nouvelles tentatives ------------------------------------------------

// erreurTemporaire signale une erreur qui vaut la peine d'être retentée.
type erreurTemporaire struct{ code int }

func (e erreurTemporaire) Error() string { return fmt.Sprintf("HTTP %d", e.code) }

// appeler fait une requête et classe la réponse.
func appeler(ctx context.Context, url string) error {
	req, _ := http.NewRequestWithContext(ctx, "POST", url, nil)
	rep, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	rep.Body.Close()
	switch {
	case rep.StatusCode < 300:
		return nil
	case rep.StatusCode == 429 || rep.StatusCode >= 500:
		return erreurTemporaire{rep.StatusCode}
	default:
		return fmt.Errorf("HTTP %d", rep.StatusCode) // 4xx : réessayer ne changera rien
	}
}

// reessayer appelle f jusqu'à tentatives fois, avec une attente exponentielle
// et une gigue aléatoire, et seulement pour les erreurs temporaires.
func reessayer(ctx context.Context, tentatives int, base time.Duration, r *rand.Rand, f func(context.Context) error) error {
	for i := 1; ; i++ {
		err := f(ctx)
		var tmp erreurTemporaire
		if err == nil || i == tentatives || !errors.As(err, &tmp) {
			return err
		}
		attente := base << (i - 1)                                        // 1, 2, 4, 8… fois la base
		attente = attente/2 + time.Duration(r.Int64N(int64(attente/2)+1)) // gigue : entre la moitié et le tout
		select {
		case <-time.After(attente):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func tentatives() {
	for _, n := range []int{1, 2, 3, 4} {
		hasard := rand.New(rand.NewPCG(7, 8)) // même suite de pannes pour chaque essai
		var appels atomic.Int32
		fragile := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			appels.Add(1)
			if hasard.Float64() < 0.3 {
				w.WriteHeader(http.StatusServiceUnavailable)
			}
		}))
		gigue := rand.New(rand.NewPCG(1, 2))
		reussies := 0
		for range 1000 {
			if reessayer(context.Background(), n, time.Millisecond, gigue, func(ctx context.Context) error {
				return appeler(ctx, fragile.URL)
			}) == nil {
				reussies++
			}
		}
		fragile.Close()
		fmt.Printf("%d tentative(s) au plus : %5.1f %% de commandes réussies, %4d appels au service (%.2f par commande)\n",
			n, float64(reussies)/10, appels.Load(), float64(appels.Load())/1000)
	}
}

// --- 3. La tempête -----------------------------------------------------------

func tempete() {
	var appelsBanque atomic.Int32
	banque := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		appelsBanque.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable) // la banque est en panne
	}))
	defer banque.Close()

	// relais construit un service qui appelle le suivant, en réessayant ou non.
	relais := func(suivant string, essais int) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			err := reessayer(r.Context(), essais, 0, rand.New(rand.NewPCG(1, 2)), func(ctx context.Context) error {
				return appeler(ctx, suivant)
			})
			if err != nil {
				w.WriteHeader(http.StatusServiceUnavailable)
			}
		}))
	}
	for _, cas := range []struct {
		nom          string
		chaque, bord int
	}{
		{"chaque couche réessaie 3 fois     ", 3, 3},
		{"seule la boutique réessaie 3 fois ", 1, 3},
	} {
		appelsBanque.Store(0)
		paiement := relais(banque.URL, cas.chaque)
		commande := relais(paiement.URL, cas.chaque)
		reessayer(context.Background(), cas.bord, 0, rand.New(rand.NewPCG(1, 2)), func(ctx context.Context) error {
			return appeler(ctx, commande.URL)
		})
		paiement.Close()
		commande.Close()
		fmt.Printf("%s: 1 commande → %2d appels à la banque en panne\n", cas.nom, appelsBanque.Load())
	}
}

// --- 4. Le coupe-circuit ----------------------------------------------------

type coupeCircuit struct {
	etat     string // fermé, ouvert, semi-ouvert
	echecs   int
	seuil    int
	pause    time.Duration
	ouvertLe time.Duration
}

// autoriser dit si l'appel peut partir à l'instant t.
func (c *coupeCircuit) autoriser(t time.Duration) bool {
	if c.etat == "ouvert" && t-c.ouvertLe >= c.pause {
		c.etat = "semi-ouvert" // laisser passer un appel d'essai
		return true
	}
	return c.etat == "fermé"
}

// resultat enregistre l'issue de l'appel, et décrit le changement d'état.
func (c *coupeCircuit) resultat(t time.Duration, ok bool) (changement string) {
	avant := c.etat
	switch {
	case ok:
		c.etat, c.echecs = "fermé", 0
	case c.etat == "semi-ouvert":
		c.etat, c.ouvertLe = "ouvert", t
	default:
		c.echecs++
		if c.echecs >= c.seuil {
			c.etat, c.ouvertLe = "ouvert", t
		}
	}
	switch {
	case avant == "semi-ouvert" && ok:
		return "appel d'essai réussi : fermé"
	case avant == "semi-ouvert":
		return "appel d'essai en échec : ouvert pour 500 ms de plus"
	case c.etat != avant:
		return fmt.Sprintf("%d échecs de suite : ouvert pour 500 ms", c.seuil)
	}
	return ""
}

func coupe() {
	// Une commande toutes les 10 ms pendant 2 s ; le paiement est en panne de
	// 500 ms à 1 500 ms. Un appel en panne coûte un délai d'attente de 100 ms.
	enPanne := func(t time.Duration) bool { return t >= 500*time.Millisecond && t < 1500*time.Millisecond }
	for _, avecCoupe := range []bool{false, true} {
		c := &coupeCircuit{etat: "fermé", seuil: 5, pause: 500 * time.Millisecond}
		appels, echecs, rapides := 0, 0, 0
		for t := time.Duration(0); t < 2*time.Second; t += 10 * time.Millisecond {
			if avecCoupe && !c.autoriser(t) {
				rapides++ // refus immédiat, sans appeler le service
				continue
			}
			appels++
			ok := !enPanne(t)
			if !ok {
				echecs++
			}
			if avecCoupe {
				if quoi := c.resultat(t, ok); quoi != "" {
					fmt.Printf("   t = %4d ms : %s\n", t.Milliseconds(), quoi)
				}
			}
		}
		nom := "sans coupe-circuit"
		if avecCoupe {
			nom = "avec coupe-circuit"
		}
		fmt.Printf("%s : %3d appels au paiement, %3d délais d'attente de 100 ms, %3d refus immédiats\n",
			nom, appels, echecs, rapides)
	}
}

// --- 5. La limitation de débit -----------------------------------------------

func debit() {
	// Le service accepte 100 requêtes par seconde, avec une rafale de 10. Un
	// client en envoie 300 par seconde pendant une seconde.
	depart := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	limite := rate.NewLimiter(100, 10)
	acceptees, premierRefus := 0, -1
	for i := range 300 {
		t := depart.Add(time.Duration(i) * time.Second / 300)
		if limite.AllowN(t, 1) {
			acceptees++
		} else if premierRefus < 0 {
			premierRefus = i
		}
	}
	fmt.Printf("300 requêtes en 1 s : %d acceptées, %d refusées par 429 Too Many Requests\n", acceptees, 300-acceptees)
	fmt.Printf("premier refus : la requête n° %d (la rafale de 10, plus les jetons regagnés pendant ce temps)\n", premierRefus+1)
}

func main() {
	fmt.Println("=== 1. Un service de paiement qui répond en 1 s")
	delais()
	fmt.Println("\n=== 2. Réessayer sur un service qui échoue 30 % du temps (1 000 commandes)")
	tentatives()
	fmt.Println("\n=== 3. La tempête : boutique → commande → paiement → banque en panne")
	tempete()
	fmt.Println("\n=== 4. Coupe-circuit : panne du paiement de 500 à 1 500 ms (seuil 5 échecs, pause 500 ms)")
	coupe()
	fmt.Println("\n=== 5. Limitation de débit : seau à jetons de 100 par seconde, rafale de 10")
	debit()
}
