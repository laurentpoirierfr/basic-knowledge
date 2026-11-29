---
title: "III.3.1 Le problème"
weight: 1
---

# III.3.1 Le problème

## Le handler qui fait tout

La première version d'un service ressemble souvent à ceci : une fonction par route, qui fait tout.

```go
// Non compilé : la version « tout dans le handler », pour comparaison.
func passerCommande(w http.ResponseWriter, r *http.Request) {
	var d demande
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil { /* 400 */ }
	sousTotal := 0
	for _, l := range d.Lignes {
		if l.Quantite < 1 || l.Quantite > 10 { /* 422 */ }
		var prix int
		db.QueryRow(r.Context(), `SELECT prix_centimes FROM produit WHERE code = $1`,
			l.Produit).Scan(&prix)
		sousTotal += prix * l.Quantite
	}
	frais := 490
	if sousTotal >= 5000 {
		frais = 0
	}
	// BEGIN, INSERT INTO commande, INSERT INTO ligne_commande, COMMIT
	// w.WriteHeader(201), json.NewEncoder(w).Encode(...)
}
```

![Un seul handler HTTP décode le JSON, applique les règles métier, lit et écrit en SQL et répond : les règles sont prisonnières du HTTP et de la base](handler.svg)

Pour un premier jet, c'est lisible. Le problème apparaît quand le service grandit.

## Ce qu'il coûte

- **Tester une règle demande toute la tuyauterie.** Pour vérifier que la livraison est offerte à 50 €, il faut une requête HTTP, une base PostgreSQL, un produit inséré, puis relire la réponse JSON. Le test est lent, fragile, et on en écrit moins.
- **Les règles se dupliquent.** Le jour où une commande arrive aussi par un message (une marketplace) ou par un script d'import, on copie le calcul du franco. Une copie finira par diverger ([chapitre I.5](../../../donnees/normalisation/), le même problème dans le code).
- **Changer de tuyauterie touche aux règles.** Passer de `database/sql` à `pgx`, du JSON à gRPC, ajouter un cache : chaque changement technique ouvre la fonction qui contient le métier.
- **Le métier ne se lit plus.** Les trois règles de la boutique sont noyées dans trente lignes de décodage, de SQL et de codes HTTP. Un collègue qui cherche « comment sont calculés les frais de port » doit lire tout le reste.

Le remède n'est pas de découper en couches techniques (contrôleur, service, DAO) : si la couche « service » importe le paquet SQL, les règles restent prisonnières de la base. Il faut **inverser** la dépendance : ce sont les détails techniques qui dépendent des règles, pas l'inverse. C'est l'objet de la [page suivante](../ports-adaptateurs/).
