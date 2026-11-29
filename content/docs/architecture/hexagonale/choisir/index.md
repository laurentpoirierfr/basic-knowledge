---
title: "III.3.3 Ce que ça apporte, ce que ça coûte"
weight: 3
---

# III.3.3 Ce que ça apporte, ce que ça coûte

## Des règles testées sans tuyauterie

Les tests du domaine branchent le service sur l'adaptateur en mémoire : ni base, ni serveur HTTP.

```go
func nouveau() *commande.Service {
	b := memoire.NouvelleBoutique(map[string]int{"casque": 4990, "souris": 1990})
	return commande.NouveauService(b, b, memoire.HorlogeFixe(midi), &memoire.Sequence{})
}

func TestFraisDePortSous50Euros(t *testing.T) {
	c, err := nouveau().Passer(context.Background(), "ana", []commande.Demande{{"souris", 1}})
	// … attendu : frais 490, total 2480
}
```

```text
=== 1. Les tests du domaine : ni base de données, ni HTTP
--- PASS: TestLeDomaineNImporteQueLaBibliothequeStandard
--- PASS: TestLivraisonOfferteAPartirDe50Euros
--- PASS: TestFraisDePortSous50Euros
--- PASS: TestDemandesRefusees
--- PASS: TestDateEtIdentifiantViennentDesPorts
ok  	github.com/laurentpoirierfr/basic-knowledge/exemples/hexagonale/internal/commande
```

Ces tests prennent quelques millisecondes : on peut en écrire un par règle et par cas limite. L'horloge et les identifiants étant des ports, la date et le numéro de commande sont connus d'avance.

## Une règle d'architecture qui se vérifie

Le premier test n'éprouve pas une règle métier : il fait respecter le sens des dépendances. Il échoue si le domaine importe autre chose que la bibliothèque standard :

```go
sortie, err := exec.Command("go", "list", "-deps",
	"-f", "{{if not .Standard}}{{.ImportPath}}{{end}}", ".").Output()
// … toute dépendance autre que internal/commande fait échouer le test
```

En y glissant pour l'essai une importation de pgx, le test échoue aussitôt (premières lignes) :

```text
--- FAIL: TestLeDomaineNImporteQueLaBibliothequeStandard
    architecture_test.go:21: le domaine dépend de github.com/jackc/pgx/v5/internal/pgio
```

Une règle d'architecture écrite dans un wiki s'oublie ; écrite dans un test, elle tient.

## Des adaptateurs interchangeables

Le même scénario HTTP, joué sur les deux câblages (sortie abrégée ; la sortie complète est dans `resultats.txt`) :

```text
=== 3. Le scénario HTTP, domaine branché sur l'adaptateur en mémoire
POST /commandes {"client":"ana","lignes":[{"produit":"casque","quantite":2}]}
  → 201 {"id":"c-0001", … ,"fraisPortCentimes":0,"totalCentimes":9980, … }
POST /commandes {"client":"ana","lignes":[{"produit":"souris","quantite":1}]}
  → 201 {"id":"c-0002", … ,"fraisPortCentimes":490,"totalCentimes":2480, … }
POST /commandes {"client":"ana","lignes":[]}
  → 422 {"title":"Commande invalide","status":422,"detail":"commande invalide : le panier est vide"}
GET /commandes/c-9999
  → 404 {"title":"Commande introuvable","status":404}

=== 4. Le même scénario, domaine branché sur l'adaptateur PostgreSQL
réponses identiques à celles de l'adaptateur en mémoire : 6 sur 6
lignes écrites dans la table ligne_commande : 2
```

L'adaptateur en mémoire n'est pas un jouet : il a le même comportement observable que l'adaptateur PostgreSQL, et la démonstration le vérifie. C'est ce qui autorise à tester le domaine contre lui. L'adaptateur PostgreSQL garde ses propres tests, contre une vraie base : c'est là que se vérifient les transactions et les contraintes.

## Les paquets Go

Une organisation qui suffit pour la plupart des services :

```text
exemples/hexagonale/
├── main.go                      le câblage
└── internal/
    ├── commande/                le domaine : règles, ports, service, tests
    └── adaptateur/
        ├── web/                 entrant : HTTP et JSON
        ├── postgres/            sortant : pgx, schema.sql embarqué
        └── memoire/             sortant : tests et démonstrations
```

Pas de dossiers `domain/`, `application/`, `infrastructure/` imbriqués sur cinq niveaux : un paquet par domaine, un paquet par adaptateur. `internal/` empêche les autres modules d'importer ces paquets.

## Ce que ça coûte, et quand s'en passer

Le découpage a un prix : plus de paquets, des interfaces, des conversions entre les types du domaine et ceux des adaptateurs (`commandeJSON`, les lignes SQL). Pour un service qui ne fait que lire et écrire des lignes, sans règle métier, ce prix n'achète rien.

| Situation | Choix |
|---|---|
| Des règles métier qui comptent (prix, droits, états) | hexagonale |
| Plusieurs entrées (HTTP, messages, imports) vers les mêmes règles | hexagonale |
| Un service qui vivra des années, une base ou un fournisseur qui peut changer | hexagonale |
| Un CRUD sans règle, un script, un prototype jetable | un handler simple suffit |
| Un service qui ne fait que transformer et relayer des messages | un handler simple suffit |

Le bon réflexe est progressif : commencer simple, et sortir les règles dans un domaine **dès la première règle métier qui mérite un test**. Le reste du découpage vient alors naturellement.

## La démonstration

Le script [`exemples/hexagonale/demo.sh`](https://github.com/laurentpoirierfr/basic-knowledge/tree/main/exemples/hexagonale) lance les tests du domaine, liste les dépendances de chaque paquet, démarre PostgreSQL 18, puis joue le scénario HTTP sur les deux câblages. Sa sortie est identique d'une exécution à l'autre. Sortie complète : [`resultats.txt`](https://github.com/laurentpoirierfr/basic-knowledge/blob/main/exemples/hexagonale/resultats.txt).

## Ce qu'il faut retenir du chapitre

- **Les règles au centre, la tuyauterie autour** : le domaine n'importe que la bibliothèque standard.
- **Un port est une interface déclarée par le domaine**, avec ses mots ; l'heure et les identifiants sont des ports aussi.
- **Un adaptateur branche un port sur une technique** : HTTP et JSON à l'entrée, PostgreSQL ou la mémoire à la sortie. Il traduit aussi les erreurs.
- **Toutes les dépendances pointent vers le domaine**, et un test le vérifie.
- **Le gain se mesure en tests** : des règles testées en millisecondes, et des adaptateurs interchangeables. Pour un CRUD sans règle, un handler simple suffit.
