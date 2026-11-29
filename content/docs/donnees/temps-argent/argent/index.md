---
title: "I.7.3 L'argent"
weight: 3
---

# I.7.3 L'argent

Un montant doit être **exact au centime**, et le rester après chaque addition, chaque multiplication par un taux, chaque répartition. Les nombres à virgule flottante (`float64` en Go, `float8` ou `double precision` en SQL) ne le permettent pas.

## Pourquoi pas la virgule flottante

Un nombre à virgule flottante est stocké en binaire. Comme 1/3 n'a pas d'écriture décimale finie, 0,1 n'a pas d'écriture binaire finie : il est arrondi au nombre binaire le plus proche, et ces petites erreurs s'accumulent. Le programme Go de la démonstration :

```text
=== 1. float64 n'est pas fait pour l'argent
0.1 + 0.2 == 0.3 ?            false (0.1 + 0.2 = 0.30000000000000004)
1 000 000 × 0,10 € en float64 : 100000.00000133288
1 000 000 × 0,10 € en centimes : 100000,00 €
arrondi de 2.675 € : math.Round 2.68, fmt %.2f 2.67, en entiers 2,68 €
arrondi de 1.005 € : math.Round 1.00, fmt %.2f 1.00, en entiers 1,01 €
```

- **Les erreurs s'accumulent** : un million de lignes à 0,10 € ne font pas 100 000 €.
- **L'arrondi devient imprévisible** : 1,005 € vaut en réalité 1,004 999… en `float64`, et s'arrondit à 1,00 €. Pour 2,675 €, deux fonctions d'arrondi de la bibliothèque standard ne donnent même pas le même résultat.

PostgreSQL donne exactement la même erreur, puisque `float8` suit la même norme (IEEE 754) :

```text
=== 6. Et l'argent en SQL : float8 ou numeric
 float8 : 0,1 + 0,2 = 0,3 ? | numeric : 0,1 + 0,2 = 0,3 ?
----------------------------+-----------------------------
 f                          | t

 1 000 000 × 0,10 en float8 | en numeric(12,2)
----------------------------+------------------
         100000.00000133288 |        100000.00
```

> [!WARNING]
> En Go, `0.1 + 0.2 == 0.3` écrit tel quel dans le code vaut `true` : le compilateur calcule les **constantes** en précision arbitraire, avant toute conversion en `float64`. L'erreur n'apparaît qu'avec des variables, c'est-à-dire avec de vraies données. Un test écrit avec des constantes peut donc passer et masquer le problème.

## Ce qu'on utilise à la place

- **En base : `numeric(12,2)`**, un décimal exact. Douze chiffres dont deux après la virgule vont jusqu'à 9 999 999 999,99 €. Plus lent que `float8` en calcul, mais un montant n'est pas un calcul scientifique.
- **En Go : des centimes dans un entier** (`int64`), ou un type décimal (bibliothèque `shopspring/decimal`, ou `pgtype.Numeric` de `pgx`). Les centimes entiers sont simples et rapides, à condition de ne jamais les mélanger à des euros.
- **Avec la devise.** Un montant sans devise est ambigu : on garde le code ISO 4217 (`EUR`) à côté du montant. Toutes les devises n'ont pas deux décimales : le yen n'en a aucune, le dinar tunisien en a trois.

Le type du programme de démonstration :

```go
// Centimes est un montant en centimes d'euro : un entier, donc exact.
type Centimes int64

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
```

## Où arrondir

Même exact, un calcul de TVA impose un arrondi au centime. La question est **à quel moment** :

```text
=== 2. TVA à 20 % : par ligne ou sur le total ?
ligne 1 : 0,99 € HT, TVA 0,20 € (0.198 € arrondi)
ligne 2 : 0,99 € HT, TVA 0,20 € (0.198 € arrondi)
ligne 3 : 0,99 € HT, TVA 0,20 € (0.198 € arrondi)
TVA arrondie par ligne, puis additionnée : 0,60 €
TVA calculée sur le total HT (2,97 €)  :  0,59 €
```

Les deux méthodes sont défendables, mais une facture doit en appliquer une seule, toujours la même, et tous les systèmes qui recalculent la facture (la boutique, la comptabilité, l'export vers l'expert-comptable) doivent appliquer la même. Sinon, les totaux divergent d'un centime, et la réconciliation coûte des heures.

La règle d'arrondi elle-même est un choix. L'arrondi commercial envoie la moitié vers le haut (2,675 → 2,68). L'arrondi bancaire envoie la moitié vers le chiffre pair (2,675 → 2,68, 2,665 → 2,66), ce qui évite un biais sur de grands volumes. `round()` de PostgreSQL sur un `numeric` et `math.Round` en Go arrondissent la moitié en s'éloignant de zéro ; `math.RoundToEven` applique l'arrondi bancaire.

## Répartir sans perdre de centime

Une remise de 10 € sur une commande de trois lignes doit être répartie entre les lignes, pour la facture et pour la comptabilité. La division naïve perd un centime :

![Répartir 10 € sur trois lignes : la division naïve donne 3 × 3,33 € et perd un centime ; les plus grands restes donnent 3,34 € + 3,33 € + 3,33 €](repartition.svg)

La méthode des **plus grands restes** corrige cela. Chaque part reçoit sa valeur arrondie vers le bas, puis les centimes manquants vont, un par un, aux parts qui avaient le plus grand reste. La somme est toujours exacte, et aucune part ne s'écarte de plus d'un centime de sa valeur exacte.

```go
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
```

```text
=== 3. Répartir une remise de 10,00 € sur trois lignes égales
division naïve : 3 × 3,33 € = 9,99 € (il manque 0,01 €)
plus grands restes : 3,34 € + 3,33 € + 3,33 € = 10,00 €

=== 4. Au prorata : 10,00 € sur des lignes de 19,90 €, 5,00 € et 2,50 €
parts : 7,26 € + 1,83 € + 0,91 € = 10,00 €
```

## Les démonstrations

- **Le temps** : [`demo.sh`](../fuseaux/demo.sh) lance PostgreSQL 18 et rejoue [`demo.sql`](../fuseaux/demo.sql), qui contient aussi la comparaison `float8` et `numeric`. Sortie : [`resultats.txt`](../fuseaux/resultats.txt).
- **L'argent** : le programme Go [`exemples/argent`](https://github.com/laurentpoirierfr/basic-knowledge/tree/main/exemples/argent), sans conteneur : `go run .`.

Les dates sont fixées et les calculs exacts : les résultats sont identiques à chaque exécution.

## Ce qu'il faut retenir du chapitre

- **Un événement se stocke en `timestamptz`, un jour métier en `date`.** `timestamp` perd le fuseau à l'écriture, et personne ne peut le retrouver.
- **Le « jour » d'un instant dépend d'un fuseau, qu'on nomme** : `AT TIME ZONE 'Europe/Paris'`, jamais le réglage implicite de la session.
- **Un jour n'est pas 24 heures** : `interval '1 day'` et `AddDate`, ou `'24 hours'` et `Add`, selon qu'on veut une date ou une durée.
- **Jamais de `float` pour l'argent** : `numeric` en base, centimes entiers ou décimal en Go, avec la devise.
- **Arrondir à un seul endroit, selon une seule règle, et répartir par les plus grands restes** : la somme des parts doit toujours retomber sur le total.
