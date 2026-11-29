---
title: "III.9.1 Que tester, à quel prix"
weight: 1
---

# III.9.1 Que tester, à quel prix

## La pyramide des tests

Tous les tests n'ont pas le même coût, ni la même valeur. On les range classiquement en étages :

![La pyramide des tests : beaucoup de tests unitaires rapides à la base, puis des tests d'intégration, des tests de contrat, et quelques tests de bout en bout au sommet](pyramide.svg)

- **Les tests unitaires** vérifient une règle, isolée de tout le reste : le calcul du total, la validation d'une commande. Ils s'exécutent en millisecondes, on en écrit des centaines, et quand l'un échoue, il dit exactement quelle règle a cassé.
- **Les tests d'intégration** vérifient qu'un morceau de code et une vraie dépendance s'entendent : le dépôt et PostgreSQL, le consommateur et la file de messages. Ils prennent quelques secondes.
- **Les tests de contrat** vérifient que deux services se comprennent, sans les démarrer ensemble ([page III.9.3](../contrats/)).
- **Les tests de bout en bout** déroulent un parcours complet, du navigateur à la base, à travers tous les services. Ils donnent la plus grande confiance, mais sont lents, fragiles (un service de recette indisponible et tout échoue), et ne disent pas où est le problème. On en garde quelques-uns, pour les parcours vitaux : passer une commande, payer.

La forme de pyramide est un conseil d'**économie** : chaque règle se teste à l'étage le plus bas possible. Un calcul de frais de port testé de bout en bout prend une minute et casse pour mille raisons ; testé à l'unité, il prend une microseconde et ne casse que si le calcul change.

L'architecture hexagonale ([chapitre III.3](../../hexagonale/)) rend cette pyramide possible : un domaine qui n'importe que la bibliothèque standard se teste entièrement à l'unité.

## Les tests pilotés par table

En Go, l'idiome pour tester une règle est le **test piloté par table** : une liste de cas, et une seule boucle qui les vérifie. Ajouter un cas, c'est ajouter une ligne.

```go
cas := []struct {
	nom     string
	lignes  []Ligne
	code    string
	attendu Total
	err     error
}{
	{"sous le franco", []Ligne{casque}, "", Total{4990, 0, 490, 5480}, nil},
	{"pile au franco", []Ligne{{"clavier", 1, 5000}}, "", Total{5000, 0, 0, 5000}, nil},
	{"au-dessus du franco", []Ligne{{"casque", 2, 4990}}, "", Total{9980, 0, 0, 9980}, nil},
	{"la remise fait repasser sous le franco", []Ligne{{"clavier", 1, 5400}}, "BIENVENUE10", Total{5400, 540, 490, 5350}, nil},
	{"remise arrondie au centime inférieur", []Ligne{{"stylo", 1, 999}}, "BIENVENUE10", Total{999, 99, 490, 1390}, nil},
	{"code inconnu", []Ligne{casque}, "GRATUIT", Total{}, ErrCodeInconnu},
}
for _, c := range cas {
	t.Run(c.nom, func(t *testing.T) {
		obtenu, err := Calculer(c.lignes, c.code)
		// … comparer à c.attendu et c.err
	})
}
```

```text
=== 1. Le domaine : un test piloté par table
--- PASS: TestCalculer
    --- PASS: TestCalculer/sous_le_franco
    --- PASS: TestCalculer/pile_au_franco
    --- PASS: TestCalculer/au-dessus_du_franco
    --- PASS: TestCalculer/la_remise_fait_repasser_sous_le_franco
    --- PASS: TestCalculer/remise_arrondie_au_centime_inférieur
    --- PASS: TestCalculer/code_inconnu
ok  	commande
```

Les bons cas sont les **cas limites** : pile au seuil du franco (50,00 €), juste en dessous, une remise qui fait repasser sous le seuil, un arrondi de centime ([chapitre I.7](../../../donnees/temps-argent/)), une entrée refusée. Le cas nominal, lui, est rarement celui qui casse.

## Ce qu'on ne teste pas

- **Le code de la bibliothèque standard ou des dépendances** : on teste son usage, pas `net/http`.
- **Le détail d'implémentation** : un test qui vérifie qu'une fonction privée est appelée deux fois casse à chaque réécriture, sans protéger aucun comportement.
- **Les chiffres de couverture pour eux-mêmes** : 100 % de lignes exécutées ne veut pas dire 100 % de cas vérifiés. La couverture sert à trouver le code **jamais** exécuté par les tests, pas à mesurer leur qualité.

Un test se juge à une question : **s'il passe, qu'est-ce que je sais de plus ?** La [page suivante](../vraie-base/) montre un test qui passe et ne prouve rien.
