---
title: "II.7.3 Filtres, tri et index"
weight: 3
---

# II.7.3 Filtres, tri et index

## Le filtre change l'index

L'écran du service client filtre par client : les 20 commandes les plus récentes de `client-42`, qui en a 200 sur un million. L'index du tri, `(cree_le DESC, id DESC)`, ne connaît pas le client : PostgreSQL parcourt les commandes récentes de tout le monde, et écarte celles des autres clients jusqu'à en trouver 20.

```text
=== 5. Filtrer par client : 20 commandes de client-42, les plus récentes
index (cree_le DESC, id DESC)         : Index Scan commande_cree_le_idx, 99959 lignes lues, environ 11 ms
index (client, cree_le DESC, id DESC) : Index Only Scan commande_client_cree_le_idx, 20 lignes lues, moins de 1 ms
```

L'index composite `(client, cree_le DESC, id DESC)` range les commandes de chaque client côte à côte, déjà triées :

![L'index composite (client, cree_le DESC, id DESC) range les commandes d'un client côte à côte, déjà triées : la page se lit en 20 entrées](index-composite.svg)

PostgreSQL descend jusqu'à `client-42`, lit 20 entrées, et s'arrête. Ici, la requête ne demande que `id` et `cree_le`, tous deux dans l'index : PostgreSQL ne touche même pas à la table (*Index Only Scan*). C'est la règle du [chapitre I.8](../../../donnees/index/composite/) : **d'abord les colonnes filtrées par égalité, ensuite celles du tri**, dans le même sens, avec le départage à la fin.

Chaque combinaison de filtre et de tri que l'API propose demande son index. D'où l'intérêt de ne proposer que les combinaisons utiles : « par client, les plus récentes », oui ; « n'importe quel champ, dans n'importe quel ordre », non, sauf à accepter des parcours de table.

## Une API qui pagine par jeton

La démonstration expose `GET /commandes?client=…&limite=…&apres=…` :

```go
limite = min(max(limite, 1), 100) // jamais plus de 100 par page
// … décoder le jeton apres, ou partir du plus récent
// On lit une ligne de plus que la page : elle dit s'il y a une suite.
rows, err := db.Query(r.Context(), `SELECT id, total_centimes, cree_le FROM commande
	WHERE client = $1 AND (cree_le, id) < ($2, $3)
	ORDER BY cree_le DESC, id DESC LIMIT $4`, q.Get("client"), c.Cree, c.ID, limite+1)
// …
if len(page) > limite {
	reponse.Commandes = page[:limite]
	dernier := page[limite-1]
	reponse.Suivant = encoder(curseur{dernier.CreeLe.UTC(), dernier.ID})
}
```

```text
parcours complet : 4 pages, 200 commandes, la dernière page sans "suivant"
GET …&apres=pas-un-jeton → 400 curseur invalide
```

Quelques règles pour l'API :

- **Une taille de page bornée**, avec une valeur par défaut : un client qui demande `limite=1000000` ne doit pas faire tomber la base.
- **Lire une ligne de plus** pour savoir s'il y a une suite, plutôt que compter.
- **Le jeton dans la réponse**, dans un champ `suivant` ou dans un en-tête `Link` (`rel="next"`) ; pas de jeton quand il n'y a plus rien.
- **Le jeton lié à la requête** : il n'a de sens qu'avec les mêmes filtres et le même tri. On peut les inclure dans le jeton, et refuser un jeton utilisé avec d'autres filtres.
- **Des noms cohérents** pour les paramètres, comme ceux de l'[annexe B](../../../annexes/nommage/api-rest/).

## Et la recherche ?

Filtrer par client ou par statut, c'est une égalité, servie par un index B-tree. Chercher « moulin café » dans les libellés est autre chose : une recherche de mots, avec des variantes (« moulins », « cafés »). PostgreSQL le fait avec sa recherche plein texte (`tsvector`, `tsquery`, index GIN), et le trigramme (`pg_trgm`) pour les recherches approximatives ; au-delà, un moteur dédié reçoit une copie des données ([annexe A.4](../../../annexes/postgresql/limites/)). Dans tous les cas, la pagination par curseur s'applique aux résultats triés, à condition de départager les égalités de pertinence par l'identifiant.

## La démonstration

Le script [`exemples/pagination/demo.sh`](https://github.com/laurentpoirierfr/basic-knowledge/tree/main/exemples/pagination) démarre PostgreSQL 18, crée un million de commandes (`schema.sql`, chargé par `//go:embed`), et lance le programme Go. Les nombres de lignes lues viennent d'`EXPLAIN ANALYZE` et ne varient pas ; les durées, médianes de trois exécutions, varient d'un passage à l'autre (de 98 à 109 ms pour la page 25 000 avec `OFFSET`, sur deux exécutions). Sortie complète : [`resultats.txt`](https://github.com/laurentpoirierfr/basic-knowledge/blob/main/exemples/pagination/resultats.txt).

## Ce qu'il faut retenir du chapitre

- **`OFFSET` lit et jette** toutes les lignes qui précèdent la page : son coût croît avec la profondeur, et les données qui changent font répéter ou sauter des lignes.
- **Le curseur reprend après la dernière ligne vue** : coût constant, pas de doublon ni de saut. On perd le saut à une page précise.
- **Un tri total** : toujours terminer par une colonne unique, la même dans le tri, le curseur et l'index.
- **Un jeton opaque**, une taille de page bornée, une ligne de plus pour savoir s'il y a une suite, `400` pour un jeton invalide.
- **Un index par combinaison de filtre et de tri** proposée : d'abord l'égalité, ensuite le tri, puis le départage.
