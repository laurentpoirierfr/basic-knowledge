---
title: "III.3.2 Ports et adaptateurs"
weight: 2
---

# III.3.2 Ports et adaptateurs

L'architecture hexagonale a été décrite par Alistair Cockburn en 2005. L'hexagone n'a rien de magique : il donne seulement de la place pour dessiner plusieurs adaptateurs autour du centre. Trois mots suffisent.

![Le domaine au centre de l'hexagone ; à gauche les adaptateurs entrants qui l'appellent, à droite les adaptateurs sortants qui implémentent ses ports ; toutes les dépendances pointent vers le domaine](hexagone.svg)

## Le domaine

Le **domaine** contient les règles, et rien d'autre. En Go, c'est un paquet, ici `internal/commande`, qui n'importe que la bibliothèque standard : ni `net/http`, ni `pgx`, ni même d'étiquettes `json` sur ses types.

```go
func (s *Service) Passer(ctx context.Context, client string, demandes []Demande) (Commande, error) {
	if len(demandes) == 0 {
		return Commande{}, fmt.Errorf("%w : le panier est vide", ErrInvalide)
	}
	c := Commande{Client: client}
	sousTotal := 0
	for _, d := range demandes {
		if d.Quantite < 1 || d.Quantite > QuantiteMax {
			return Commande{}, fmt.Errorf("%w : quantité %d pour %q, attendu de 1 à %d",
				ErrInvalide, d.Quantite, d.Produit, QuantiteMax)
		}
		prix, trouve, err := s.catalogue.Prix(ctx, d.Produit)
		// … produit inconnu : ErrInvalide
		c.Lignes = append(c.Lignes, Ligne{Produit: d.Produit, Quantite: d.Quantite, PrixCentimes: prix})
		sousTotal += prix * d.Quantite
	}
	c.FraisPortCentimes = fraisDePort(sousTotal)
	c.TotalCentimes = sousTotal + c.FraisPortCentimes
	c.ID = s.ids.Nouveau()
	c.PasseeLe = s.horloge.Maintenant()
	// … s.depot.Enregistrer(ctx, c)
}
```

Le domaine parle de commandes, de catalogue et de dépôt, jamais de tables ni de routes. Ses erreurs (`ErrInvalide`, `ErrIntrouvable`) sont les siennes ; c'est aux adaptateurs de les traduire.

## Les ports

Un **port** est une interface, déclarée **par le domaine**, avec ses mots à lui :

```go
// Les ports sortants : ce dont le domaine a besoin.
type Catalogue interface {
	Prix(ctx context.Context, produit string) (centimes int, trouve bool, err error)
}
type Depot interface {
	Enregistrer(ctx context.Context, c Commande) error
	Trouver(ctx context.Context, id string) (Commande, error)
}
type Horloge interface{ Maintenant() time.Time }
type Identifiants interface{ Nouveau() string }
```

- Les **ports sortants** décrivent ce dont le domaine a besoin : un catalogue, un dépôt, l'heure, des identifiants. L'heure et les identifiants sont des ports aussi : un domaine qui appelle `time.Now()` ne se teste pas de façon reproductible.
- Le **port entrant** décrit ce que le domaine sait faire : ici, le `Service` et ses méthodes `Passer` et `Trouver`.

C'est l'idiome Go : **l'interface se déclare chez celui qui l'utilise**, pas chez celui qui l'implémente. Le domaine n'a pas à savoir qu'un paquet `postgres` existe.

## Les adaptateurs

Un **adaptateur** branche un port sur une technique.

- Les **adaptateurs entrants** reçoivent une demande du monde extérieur et appellent le domaine. L'adaptateur `web` décode le JSON, appelle `Passer`, et traduit les erreurs du domaine en codes HTTP et en `problem+json` ([chapitre II.5](../../../echanges/erreurs-api/)) :

  ```go
  switch {
  case errors.Is(err, commande.ErrInvalide):
  	probleme(w, http.StatusUnprocessableEntity, "Commande invalide", err.Error())
  case errors.Is(err, commande.ErrIntrouvable):
  	probleme(w, http.StatusNotFound, "Commande introuvable", "")
  ```

  Un consommateur de messages ou une commande en ligne de commande seraient d'autres adaptateurs entrants, qui appelleraient le **même** `Passer`.
- Les **adaptateurs sortants** implémentent les ports. L'adaptateur `postgres` connaît les tables, le SQL (son schéma est un fichier `schema.sql` chargé par `//go:embed`) et la transaction qui écrit la commande avec ses lignes. L'adaptateur `memoire` implémente les mêmes ports avec une `map`, une horloge fixe et une séquence `c-0001`, `c-0002`.

## Le câblage

Un seul endroit connaît tout le monde : le `main`, qui choisit les adaptateurs et les branche.

```go
// Câblage 1 : le domaine sur l'adaptateur en mémoire.
m := memoire.NouvelleBoutique(prix)
enMemoire := scenario(web.Routes(commande.NouveauService(m, m, midi, &memoire.Sequence{})))

// Câblage 2 : le même domaine sur l'adaptateur PostgreSQL.
pg := postgres.NouvelleBoutique(db)
surPostgres := scenario(web.Routes(commande.NouveauService(pg, pg, midi, &memoire.Sequence{})))
```

## Le sens des dépendances

Les dépendances du code pointent **toutes vers le domaine**. À l'exécution, le domaine appelle bien PostgreSQL, mais à travers l'interface `Depot` qu'il a déclarée ; c'est l'adaptateur qui importe le domaine, jamais l'inverse. La démonstration le vérifie avec `go list -deps` :

```text
=== 2. Ce que chaque paquet importe, hors bibliothèque standard
internal/commande            → rien
internal/adaptateur/memoire  → internal/commande
internal/adaptateur/web      → internal/commande
internal/adaptateur/postgres → github.com/jackc/pgpassfile github.com/jackc/pgservicefile github.com/jackc/pgx/v5 github.com/jackc/puddle/v2 golang.org/x/sync golang.org/x/text internal/commande
```

La [page suivante](../choisir/) montre ce que ce découpage apporte, et ce qu'il coûte.
