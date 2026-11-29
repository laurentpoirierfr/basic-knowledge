---
title: "III.9.2 Une vraie base dans les tests"
weight: 2
---

# III.9.2 Une vraie base dans les tests

## Le faux qui ment

Pour tester le service de commande sans base, on remplace le dépôt PostgreSQL par un **faux** en mémoire. Celui qu'on écrit en cinq minutes ressemble à ceci :

```go
type Naif struct{ commandes map[string]Commande }

func (n *Naif) Enregistrer(_ context.Context, c Commande) error {
	n.commandes[c.ID] = c
	return nil
}

func (n *Naif) Trouver(_ context.Context, id string) (Commande, error) {
	return n.commandes[id], nil
}
```

Il ne ressemble à PostgreSQL que dans le cas nominal. Une commande enregistrée deux fois ? La `map` remplace la première sans rien dire, là où la clé primaire refuserait. Un total négatif ? Accepté, là où la contrainte `CHECK` le refuserait. Une commande absente ? Il renvoie une commande vide, sans erreur. Tous les tests du service écrits contre ce faux passent, et **aucun** ne vérifie ce que fait le service quand la base refuse : la logique d'idempotence ([chapitre II.1](../../../echanges/idempotence/)) n'est jamais exercée.

## Une suite commune pour toutes les implémentations

Le remède : écrire **une seule suite de tests pour le port** `Depot`, et la jouer contre **chaque** implémentation, le vrai dépôt comme les faux. La suite décrit le comportement attendu, contraintes comprises :

```go
func suite(t *testing.T, nouveau func(t *testing.T) Depot) {
	// …
	t.Run("un rejeu est refusé et ne remplace rien", func(t *testing.T) {
		d := nouveau(t)
		d.Enregistrer(ctx, ana)
		err := d.Enregistrer(ctx, Commande{ID: "c1", Client: "bob", TotalCentimes: 10})
		if !errors.Is(err, ErrDejaEnregistree) {
			t.Errorf("erreur %v, attendu ErrDejaEnregistree", err)
		}
		if c, _ := d.Trouver(ctx, "c1"); c.Client != "ana" {
			t.Errorf("la commande d'ana a été remplacée par celle de %s", c.Client)
		}
	})
	// … une commande absente, un total négatif
}
```

```text
=== 2. La même suite contre trois dépôts : faux fidèle, faux naïf, PostgreSQL
--- PASS: TestMemoire
    --- PASS: TestMemoire/enregistrer_puis_trouver
    --- PASS: TestMemoire/une_commande_absente_est_introuvable
    --- PASS: TestMemoire/un_rejeu_est_refusé_et_ne_remplace_rien
    --- PASS: TestMemoire/un_total_négatif_est_refusé
    depot_test.go:31: erreur <nil>, attendu ErrIntrouvable
    depot_test.go:39: erreur <nil>, attendu ErrDejaEnregistree
    depot_test.go:42: la commande d'ana a été remplacée par celle de bob
    depot_test.go:48: erreur <nil>, attendu ErrInvalide
--- FAIL: TestNaif
    --- PASS: TestNaif/enregistrer_puis_trouver
    --- FAIL: TestNaif/une_commande_absente_est_introuvable
    --- FAIL: TestNaif/un_rejeu_est_refusé_et_ne_remplace_rien
    --- FAIL: TestNaif/un_total_négatif_est_refusé
--- PASS: TestPostgres
    --- PASS: TestPostgres/enregistrer_puis_trouver
    --- PASS: TestPostgres/une_commande_absente_est_introuvable
    --- PASS: TestPostgres/un_rejeu_est_refusé_et_ne_remplace_rien
    --- PASS: TestPostgres/un_total_négatif_est_refusé
```

Le faux naïf ne passe qu'un cas sur quatre. Le faux fidèle (`Memoire`) reproduit les deux contraintes de la table et passe la suite, comme PostgreSQL : on peut s'en servir dans les tests du service, et il le restera, puisque la suite le vérifie à chaque exécution. L'adaptateur en mémoire du [chapitre III.3](../../hexagonale/choisir/) suivait la même idée.

Côté PostgreSQL, la suite vérifie aussi que l'adaptateur **traduit** les erreurs de la base en erreurs du domaine, ce qu'aucun faux ne peut tester :

```go
var pgErr *pgconn.PgError
if errors.As(err, &pgErr) {
	switch pgErr.Code {
	case "23505": // unique_violation
		return ErrDejaEnregistree
	case "23514": // check_violation
		return ErrInvalide
	}
}
```

## Des conteneurs jetables

Pour jouer la suite contre un vrai PostgreSQL, il faut une base propre, de la bonne version, sans rien installer sur la machine du développeur ni sur celle de l'intégration continue. **testcontainers** démarre un conteneur depuis le test lui-même, attend qu'il soit prêt, et le supprime à la fin :

```go
ctr, err := postgres.Run(ctx, "docker.io/library/postgres:18",
	postgres.WithDatabase("boutique"), postgres.WithUsername("test"), postgres.WithPassword("test"),
	postgres.BasicWaitStrategies(),
	testcontainers.WithLabels(map[string]string{"basic-knowledge": "tests"}))
// … t.Cleanup arrête le conteneur
url, err := ctr.ConnectionString(ctx, "sslmode=disable")
```

Le schéma est le même fichier `schema.sql` que celui de l'application, chargé par `//go:embed` : le test vérifie la vraie table, avec ses vraies contraintes. Chaque sous-test repart d'une table vide (`TRUNCATE`), dans un conteneur partagé : le démarrage, la partie lente, n'est payé qu'une fois.

```text
=== 5. Ce que coûte chaque étage (durées arrondies, variables d'une machine à l'autre)
domaine (6 cas)                       : moins de 0,01 s
dépôt en mémoire (4 cas)              : moins de 0,01 s
contrat côté fournisseur (2 cas)      : moins de 0,01 s
dépôt PostgreSQL en conteneur (4 cas) : environ 3 s, démarrage du conteneur compris
```

Trois secondes, c'est le prix de la vérité sur la base. On sépare les deux vitesses avec `testing.Short()` : `go test -short` saute les tests d'intégration pendant le développement, l'intégration continue les lance tous.

Une remarque pratique : avec podman sans privilèges, l'arrêt du réseau d'un conteneur est parfois refusé. Le test de la démonstration le signale sans échouer (`t.Logf`), et `demo.sh` supprime ensuite les conteneurs portant son étiquette.

La [page suivante](../contrats/) applique la même idée entre deux services.
