// Démonstration du chapitre II.3 : appels synchrones ou événements asynchrones.
//
// Le paiement d'une commande touche quatre services : paiement, stock,
// entrepôt et e-mails. Le programme simule 10 000 paiements répartis sur une
// heure, de deux façons :
//
//   - synchrone : la boutique appelle les quatre services l'un après l'autre,
//     et ne répond au client que si tous ont répondu ;
//   - asynchrone : la boutique n'appelle que le paiement, enregistre l'événement
//     CommandePayee (outbox), et répond ; stock, entrepôt et e-mails consomment
//     l'événement ensuite, en rejouant tant qu'ils sont indisponibles.
//
// Le temps est simulé et le tirage aléatoire a une graine fixe : les résultats
// sont identiques à chaque exécution, sans aucune attente réelle.
//
//	go run .
package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"time"
)

// Service est un service distant : sa latence habituelle, sa disponibilité, et
// une éventuelle panne ou lenteur pendant une fenêtre de temps.
type Service struct {
	Nom           string
	Latence       time.Duration // latence habituelle
	Disponibilite float64       // part des appels qui réussissent hors incident
	Panne         [2]time.Duration
	Lenteur       time.Duration // latence pendant la fenêtre de panne, si non nulle
}

// appeler simule un appel à l'instant t : réussite et durée.
func (s Service) appeler(t time.Duration, r *rand.Rand) (bool, time.Duration) {
	latence := time.Duration(float64(s.Latence) * (0.8 + 0.4*r.Float64()))
	if r.Float64() < 0.01 { // 1 % d'appels lents : une file, un ramasse-miettes, un réseau chargé
		latence *= 5
	}
	if t >= s.Panne[0] && t < s.Panne[1] {
		if s.Lenteur > 0 {
			return true, s.Lenteur
		}
		return false, 2 * time.Second // délai d'attente avant d'abandonner
	}
	return r.Float64() < s.Disponibilite, latence
}

const (
	nbCommandes  = 10_000
	duree        = time.Hour
	ecritureBase = 5 * time.Millisecond // transaction locale : commande et événement
	reessai      = 30 * time.Second     // un consommateur rejoue toutes les 30 s
)

type resultat struct {
	reussies       int
	latences       []time.Duration
	effetsEnRetard int
	retardMax      time.Duration
}

func synchrone(services []Service, graine uint64) resultat {
	r := rand.New(rand.NewPCG(graine, 1))
	var res resultat
	for i := range nbCommandes {
		t := duree * time.Duration(i) / nbCommandes
		var total time.Duration
		ok := true
		for _, s := range services {
			reussi, d := s.appeler(t+total, r)
			total += d
			if !reussi {
				ok = false
				break
			}
		}
		res.latences = append(res.latences, total)
		if ok {
			res.reussies++
		}
	}
	return res
}

func asynchrone(services []Service, graine uint64) resultat {
	r := rand.New(rand.NewPCG(graine, 1))
	var res resultat
	paiement, consommateurs := services[0], services[1:]
	for i := range nbCommandes {
		t := duree * time.Duration(i) / nbCommandes
		reussi, d := paiement.appeler(t, r)
		res.latences = append(res.latences, d+ecritureBase)
		if !reussi {
			continue
		}
		res.reussies++
		// Chaque consommateur traite l'événement, et rejoue tant qu'il échoue.
		for _, s := range consommateurs {
			debut := t + d + ecritureBase
			essai := debut
			for {
				ok, _ := s.appeler(essai, r)
				if ok {
					break
				}
				essai += reessai
			}
			if retard := essai - debut; retard > 0 {
				res.effetsEnRetard++
				res.retardMax = max(res.retardMax, retard)
			}
		}
	}
	return res
}

func centile(l []time.Duration, p float64) time.Duration {
	s := slices.Clone(l)
	slices.Sort(s)
	return s[int(p*float64(len(s)-1))]
}

func afficher(mode string, res resultat) {
	fmt.Printf("  %-11s réussies %5.1f %%  latence médiane %6s  p99 %7s",
		mode, 100*float64(res.reussies)/nbCommandes,
		centile(res.latences, 0.5).Round(time.Millisecond), centile(res.latences, 0.99).Round(time.Millisecond))
	if mode == "asynchrone" {
		fmt.Printf("  effets en retard %4d (max %s)", res.effetsEnRetard, res.retardMax.Round(time.Second))
	}
	fmt.Println()
}

func scenario(titre string, services []Service) {
	fmt.Printf("\n=== %s\n", titre)
	theorique := 1.0
	for _, s := range services {
		theorique *= s.Disponibilite
	}
	fmt.Printf("  disponibilité théorique de la chaîne synchrone : %.2f %%\n", 100*theorique)
	afficher("synchrone", synchrone(services, 42))
	afficher("asynchrone", asynchrone(services, 42))
}

func main() {
	normal := func() []Service {
		return []Service{
			{Nom: "paiement", Latence: 120 * time.Millisecond, Disponibilite: 0.999},
			{Nom: "stock", Latence: 30 * time.Millisecond, Disponibilite: 0.999},
			{Nom: "entrepôt", Latence: 80 * time.Millisecond, Disponibilite: 0.995},
			{Nom: "e-mails", Latence: 200 * time.Millisecond, Disponibilite: 0.99},
		}
	}
	fmt.Printf("%d paiements sur une heure ; services : paiement 120 ms (99,9 %%), stock 30 ms (99,9 %%),\n", nbCommandes)
	fmt.Println("entrepôt 80 ms (99,5 %), e-mails 200 ms (99 %) ; 1 % des appels 5 fois plus lents.")

	scenario("1. Une heure ordinaire", normal())

	s := normal()
	s[2].Panne = [2]time.Duration{20 * time.Minute, 30 * time.Minute}
	scenario("2. L'entrepôt est en panne 10 minutes", s)

	s = normal()
	s[3].Panne = [2]time.Duration{20 * time.Minute, 30 * time.Minute}
	s[3].Lenteur = 4 * time.Second
	scenario("3. Le service d'e-mails répond en 4 s pendant 10 minutes", s)
}
