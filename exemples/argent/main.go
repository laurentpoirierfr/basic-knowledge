// Démonstration du chapitre I.7 (l'argent) : float64, centimes entiers,
// arrondis, TVA et répartition d'une remise.
//
//	go run .
//
// Aucun conteneur : tout se passe en mémoire, et les résultats sont les mêmes
// à chaque exécution.
package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Centimes est un montant en centimes d'euro : un entier, donc exact.
type Centimes int64

func (c Centimes) String() string {
	signe := ""
	if c < 0 {
		signe, c = "-", -c
	}
	return fmt.Sprintf("%s%d,%02d €", signe, c/100, c%100)
}

// Taux est un taux en points de base : 2000 = 20 %, 550 = 5,5 %.
type Taux int64

// Appliquer calcule montant × taux, arrondi au centime le plus proche,
// la moitié étant arrondie vers le haut (arrondi commercial).
func (t Taux) Appliquer(m Centimes) Centimes {
	n := int64(m) * int64(t) // en 1/10 000 de centime
	q, r := n/10000, n%10000
	if r*2 >= 10000 {
		q++
	}
	return Centimes(q)
}

// Repartir divise un montant entre des parts proportionnelles aux poids,
// sans perdre ni créer de centime : chaque part reçoit sa valeur arrondie
// vers le bas, puis les centimes restants vont aux plus grands restes.
func Repartir(total Centimes, poids []Centimes) []Centimes {
	var somme int64
	for _, p := range poids {
		somme += int64(p)
	}
	parts := make([]Centimes, len(poids))
	restes := make([]int64, len(poids))
	var distribue int64
	for i, p := range poids {
		n := int64(total) * int64(p)
		parts[i] = Centimes(n / somme)
		restes[i] = n % somme
		distribue += n / somme
	}
	for reste := int64(total) - distribue; reste > 0; reste-- {
		max := 0
		for i := range restes {
			if restes[i] > restes[max] {
				max = i
			}
		}
		parts[max]++
		restes[max] = -1
	}
	return parts
}

func titre(s string) { fmt.Printf("\n=== %s\n", s) }

func main() {
	titre("1. float64 n'est pas fait pour l'argent")
	// Des variables, et non des constantes : Go calcule les constantes en
	// précision arbitraire, et 0.1 + 0.2 == 0.3 écrit tel quel serait vrai.
	a, b := 0.1, 0.2
	fmt.Printf("0.1 + 0.2 == 0.3 ?            %v (0.1 + 0.2 = %s)\n", a+b == 0.3, strconv.FormatFloat(a+b, 'f', -1, 64))

	var f float64
	var c Centimes
	for range 1_000_000 {
		f += 0.10
		c += 10
	}
	fmt.Printf("1 000 000 × 0,10 € en float64 : %s\n", strconv.FormatFloat(f, 'f', -1, 64))
	fmt.Printf("1 000 000 × 0,10 € en centimes : %s\n", c)

	// Deux façons d'arrondir un float64 au centime, deux réponses pour 2,675 €,
	// et la même mauvaise réponse pour 1,005 € (qui vaut 1,00499999… en float64).
	for _, prix := range []float64{2.675, 1.005} {
		milliemes := int64(math.Round(prix * 1000)) // saisie exacte, en millièmes
		fmt.Printf("arrondi de %s € : math.Round %.2f, fmt %%.2f %s, en entiers %s\n",
			strconv.FormatFloat(prix, 'f', -1, 64), math.Round(prix*100)/100,
			fmt.Sprintf("%.2f", prix), arrondiMilliemes(milliemes))
	}

	titre("2. TVA à 20 % : par ligne ou sur le total ?")
	lignes := []Centimes{99, 99, 99}
	tva := Taux(2000)
	var tvaParLigne, totalHT Centimes
	for i, l := range lignes {
		t := tva.Appliquer(l)
		fmt.Printf("ligne %d : %s HT, TVA %s (%.3f € arrondi)\n", i+1, l, t, float64(l)*0.2/100)
		tvaParLigne += t
		totalHT += l
	}
	fmt.Printf("TVA arrondie par ligne, puis additionnée : %s\n", tvaParLigne)
	fmt.Printf("TVA calculée sur le total HT (%s)  :  %s\n", totalHT, tva.Appliquer(totalHT))

	titre("3. Répartir une remise de 10,00 € sur trois lignes égales")
	poids := []Centimes{1500, 1500, 1500}
	naif := Centimes(1000 / 3)
	fmt.Printf("division naïve : 3 × %s = %s (il manque %s)\n", naif, 3*naif, 1000-3*naif)
	parts := Repartir(1000, poids)
	fmt.Printf("plus grands restes : %s = %s\n", joindre(parts), somme(parts))

	titre("4. Au prorata : 10,00 € sur des lignes de 19,90 €, 5,00 € et 2,50 €")
	poids = []Centimes{1990, 500, 250}
	parts = Repartir(1000, poids)
	fmt.Printf("parts : %s = %s\n", joindre(parts), somme(parts))
}

// arrondiMilliemes convertit des millièmes d'euro en centimes, la moitié
// vers le haut : 2 675 millièmes (2,675 €) donnent 268 centimes.
func arrondiMilliemes(m int64) Centimes {
	q, r := m/10, m%10
	if r >= 5 {
		q++
	}
	return Centimes(q)
}

func somme(parts []Centimes) Centimes {
	var s Centimes
	for _, p := range parts {
		s += p
	}
	return s
}

func joindre(parts []Centimes) string {
	s := make([]string, len(parts))
	for i, p := range parts {
		s[i] = p.String()
	}
	return strings.Join(s, " + ")
}
