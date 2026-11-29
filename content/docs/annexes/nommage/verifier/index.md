---
title: "B.5 Vérifier et convertir"
weight: 5
---

# B.5 Vérifier et convertir

Une convention qui n'est vérifiée que par la relecture finit par être oubliée. Le paquet Go [`exemples/nommage`](https://github.com/laurentpoirierfr/basic-knowledge/tree/main/exemples/nommage) rassemble toutes les expressions régulières de cette annexe, avec des tests qui prouvent qu'elles acceptent les bons noms et refusent les mauvais, et des fonctions qui convertissent un nom d'une écriture à l'autre.

## Vérifier un nom

```go
import "github.com/laurentpoirierfr/basic-knowledge/exemples/nommage"

if err := nommage.Verifier("sql.colonne", "prixUnitaire"); err != nil {
	fmt.Println(err)
}
// sql.colonne : "prixUnitaire" ne respecte pas « colonne : snake_case » (exemple : prix_unitaire)
```

Chaque convention a une clé (`sql.colonne`, `http.chemin`, `k8s.nom`…), une expression régulière, une longueur maximale éventuelle, un exemple et sa source :

```go
type Convention struct {
	Cle         string
	Description string
	Regle       *regexp.Regexp
	LongueurMax int
	Exemple     string
	Source      string
}
```

Les expressions partagent cinq motifs de base, définis une fois :

```go
const (
	snake     = `[a-z][a-z0-9]*(_[a-z0-9]+)*`
	camel     = `[a-z][a-z0-9]*([A-Z][a-z0-9]+)*`
	pascal    = `[A-Z][a-z0-9]+([A-Z][a-z0-9]+)*`
	kebab     = `[a-z][a-z0-9]*(-[a-z0-9]+)*`
	screaming = `[A-Z][A-Z0-9]*(_[A-Z0-9]+)*`
)
```

Le programme `cmd/conventions` liste toutes les conventions, ou vérifie des noms en ligne de commande :

```text
$ go run ./cmd/conventions sql.colonne prix_unitaire prixUnitaire
✓ sql.colonne : "prix_unitaire"
✗ sql.colonne : "prixUnitaire" ne respecte pas « colonne : snake_case » (exemple : prix_unitaire)
```

## Convertir un nom

`Mots` découpe un nom en mots, quelle que soit son écriture, en gardant les sigles entiers ; les fonctions `Vers…` les réassemblent :

```go
nommage.Mots("LigneDeCommande")   // [ligne de commande]
nommage.Mots("CommandeID")        // [commande id]
nommage.Mots("HTTPClient")        // [http client]

nommage.VersSnake("prixUnitaire")       // prix_unitaire       colonne SQL, champ Protobuf
nommage.VersCamel("prix_unitaire")      // prixUnitaire        champ JSON, attribut UML
nommage.VersPascal("prixUnitaire")      // PrixUnitaire        champ Go, type
nommage.VersKebab("LigneDeCommande")    // ligne-de-commande   segment d'URL, avant le pluriel
nommage.VersScreaming("enAttente")      // EN_ATTENTE          valeur d'énumération
```

C'est la transformation de la [page B.2](../api-rest/) : à partir du nom UML, chaque couche reçoit le sien. Un générateur de code (sqlc, la génération Protobuf ou OpenAPI) applique les mêmes règles ; ces fonctions servent aux scripts, aux tests et aux outils maison.

## Les tests

Chaque convention a ses cas : des noms qui doivent passer et des noms qui doivent être refusés. Un test vérifie aussi que chaque conversion produit un nom conforme à la convention visée.

```go
"http.chemin": {
	[]string{"/commandes", "/commandes/{commandeId}/lignes", "/points-relais"},
	[]string{"/Commandes", "/commandes/{commande_id}", "/points_relais", "commandes", "/commandes/"}},
"k8s.nom": {
	[]string{"boutique-api", "pg18", "a"},
	[]string{"Boutique-API", "boutique_api", "-boutique", "boutique-", strings.Repeat("a", 64)}},
```

```text
--- PASS: TestMots (0.00s)
--- PASS: TestConversions (0.00s)
--- PASS: TestConversionsConformes (0.00s)
--- PASS: TestConventions (0.00s)
--- PASS: TestConventionInconnue (0.00s)
--- PASS: ExampleVersSnake (0.00s)
--- PASS: ExampleVerifier (0.00s)
ok  	github.com/laurentpoirierfr/basic-knowledge/exemples/nommage
```

Des tests qui passent tous du premier coup ne prouvent rien s'ils ne savent pas échouer. On l'a vérifié en affaiblissant volontairement le motif `snake_case` en `[a-zA-Z_][a-zA-Z0-9_]*` : dix vérifications échouent aussitôt, dont `"LigneCommande.go"` accepté comme nom de fichier Go et `"montantCentimes"` comme champ Protobuf.

## Contrôler une base PostgreSQL

La requête [`controle.sql`](https://github.com/laurentpoirierfr/basic-knowledge/blob/main/exemples/nommage/controle.sql) liste ce qui s'écarte des conventions de la [page B.1](../base-de-donnees/). Elle ne doit rien renvoyer :

```sql
-- Tables et colonnes qui ne sont pas en snake_case
SELECT c.relname AS table, a.attname AS colonne
FROM pg_class c
JOIN pg_namespace n ON n.oid = c.relnamespace
LEFT JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum > 0 AND NOT a.attisdropped
                         AND a.attname !~ '^[a-z][a-z0-9]*(_[a-z0-9]+)*$'
WHERE n.nspname = 'public' AND c.relkind IN ('r', 'p', 'v', 'm')
  AND (c.relname !~ '^[a-z][a-z0-9]*(_[a-z0-9]+)*$' OR a.attname IS NOT NULL)
ORDER BY 1, 2;

-- Index et contraintes sans l'un des suffixes de PostgreSQL
SELECT c.relname AS nom, 'index' AS sorte
FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
WHERE n.nspname = 'public' AND c.relkind = 'i' AND c.relname !~ '_(pkey|key|idx|excl)$'
UNION ALL
SELECT c.conname, 'contrainte'
FROM pg_constraint c JOIN pg_namespace n ON n.oid = c.connamespace
WHERE n.nspname = 'public' AND c.conname !~ '_(pkey|fkey|key|check|excl|not_null)$'
ORDER BY 1;
```

Sur une base de test où l'on a glissé quatre écarts (une table `"LigneCommande"`, une colonne `"montantTotal"`, un index `idx_commande_date` et une contrainte `montant_positif`), PostgreSQL 18 renvoie exactement ces quatre noms :

```text
     table     |   colonne
---------------+--------------
 LigneCommande |
 commande      | montantTotal

        nom        |   sorte
-------------------+------------
 idx_commande_date | index
 montant_positif   | contrainte
```

La première version de la requête signalait aussi `commande_id_not_null` : depuis PostgreSQL 18, les contraintes `NOT NULL` sont enregistrées et nommées comme les autres. Le suffixe `not_null` fait désormais partie des conventions, en SQL comme dans le paquet Go.

## Dans l'intégration continue

- **Le paquet Go** dans les tests d'un projet : vérifier les noms des routes déclarées, des métriques enregistrées, des variables d'environnement lues.
- **`controle.sql`** après les migrations, sur la base de test : une nouvelle colonne mal nommée fait échouer le pipeline.
- **Les outils de l'écosystème** quand ils existent : `buf lint` pour Protobuf, Spectral pour OpenAPI, `golangci-lint` pour Go, `promtool check metrics` pour Prometheus.
