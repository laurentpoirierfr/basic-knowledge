// Package nommage vérifie qu'un nom respecte une convention de nommage.
//
// Chaque convention de l'annexe B du livre Basic Knowledge est une expression
// régulière, éventuellement complétée d'une longueur maximale. Les expressions
// sont compilées une fois, au chargement du paquet.
//
//	if err := nommage.Verifier("sql.colonne", "prix_unitaire"); err != nil { … }
package nommage

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Convention est une règle de nommage : une expression régulière, une longueur
// maximale (0 : sans limite), un exemple conforme et la source de la règle.
type Convention struct {
	Cle         string
	Description string
	Regle       *regexp.Regexp
	LongueurMax int
	Exemple     string
	Source      string
}

const (
	snake     = `[a-z][a-z0-9]*(_[a-z0-9]+)*`
	camel     = `[a-z][a-z0-9]*([A-Z][a-z0-9]+)*`
	pascal    = `[A-Z][a-z0-9]+([A-Z][a-z0-9]+)*`
	kebab     = `[a-z][a-z0-9]*(-[a-z0-9]+)*`
	screaming = `[A-Z][A-Z0-9]*(_[A-Z0-9]+)*`
	// SemVer 2.0.0 : expression officielle de semver.org.
	semver = `(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)` +
		`(?:-((?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?` +
		`(?:\+([0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?`
	composantImage = `[a-z0-9]+((\.|_|__|-+)[a-z0-9]+)*`
)

func c(cle, description, motif string, max int, exemple, source string) Convention {
	return Convention{cle, description, regexp.MustCompile(`^(?:` + motif + `)$`), max, exemple, source}
}

var conventions = []Convention{
	// Bases de données (PostgreSQL)
	c("sql.table", "table : snake_case, au singulier", snake, 63, "ligne_commande", "PostgreSQL : identifiants de 63 octets au plus, convertis en minuscules s'ils ne sont pas entre guillemets"),
	c("sql.colonne", "colonne : snake_case", snake, 63, "prix_unitaire", "PostgreSQL"),
	c("sql.cle_etrangere", "colonne de clé étrangère : <table>_id", snake+`_id`, 63, "commande_id", "usage courant"),
	c("sql.contrainte_index", "contrainte ou index : <table>_<colonnes>_<suffixe> (suffixes de PostgreSQL)", snake+`_(pkey|fkey|key|idx|check|excl|not_null)`, 63, "commande_client_id_fkey", "noms générés par PostgreSQL (not_null depuis la version 18)"),
	c("sql.migration", "fichier de migration golang-migrate : <numéro>_<description>.(up|down).sql", `\d{6,}_`+snake+`\.(up|down)\.sql`, 0, "000004_ajouter_ean.up.sql", "golang-migrate"),

	// API et messages
	c("http.chemin", "chemin d'URL : segments kebab-case au pluriel, paramètres {camelCase}", `(/(`+kebab+`|\{`+camel+`\}))+`, 0, "/commandes/{commandeId}/lignes", "Google API Design Guide, Microsoft REST API Guidelines"),
	c("http.parametre", "paramètre de requête : camelCase", camel, 0, "dateDebut", "Google JSON Style Guide"),
	c("http.entete", "en-tête HTTP personnalisé : Mots-Avec-Tirets", `[A-Z][a-z0-9]*(-[A-Z][a-z0-9]*)*`, 0, "Idempotency-Key", "usage des RFC (Content-Type, Retry-After)"),
	c("json.champ", "champ JSON : camelCase", camel, 0, "montantCentimes", "Google JSON Style Guide"),
	c("json.champ_snake", "champ JSON, variante snake_case (à choisir une fois par API)", snake, 0, "montant_centimes", "Zalando RESTful API Guidelines"),
	c("xml.element", "élément XML : PascalCase", pascal, 0, "LigneCommande", "usage (UBL, OASIS)"),
	c("xml.attribut", "attribut XML : camelCase", camel, 0, "devise", "usage"),
	c("proto.paquet", "paquet Protobuf : minuscules, avec version", `[a-z][a-z0-9]*(\.[a-z][a-z0-9]*)*\.v\d+`, 0, "boutique.commande.v1", "Protobuf Style Guide, buf"),
	c("proto.message", "message, service ou énumération Protobuf : PascalCase", pascal, 0, "CommandePayee", "Protobuf Style Guide"),
	c("proto.champ", "champ Protobuf : snake_case", snake, 0, "montant_centimes", "Protobuf Style Guide"),
	c("proto.valeur_enum", "valeur d'énumération Protobuf : SCREAMING_SNAKE_CASE, préfixée", screaming, 0, "STATUT_COMMANDE_PAYEE", "Protobuf Style Guide"),
	c("graphql.type", "type GraphQL : PascalCase", pascal, 0, "LigneDeCommande", "spécification GraphQL (exemples)"),
	c("graphql.champ", "champ ou argument GraphQL : camelCase", camel, 0, "prixUnitaire", "spécification GraphQL (exemples)"),
	c("graphql.valeur_enum", "valeur d'énumération GraphQL : SCREAMING_SNAKE_CASE", screaming, 0, "EN_ATTENTE", "spécification GraphQL (exemples)"),
	c("evenement.type", "type d'événement : PascalCase, au participe passé", pascal, 0, "CommandePayee", "usage (chapitre II.3)"),
	c("message.sujet", "sujet ou topic : minuscules séparées par des points", kebab+`(\.`+kebab+`)+`, 0, "boutique.commande.payee", "usage (NATS, Kafka)"),

	// Code et outillage
	c("go.paquet", "paquet Go : minuscules, un mot, sans soulignement", `[a-z][a-z0-9]*`, 0, "catalogue", "Effective Go"),
	c("go.exporte", "identifiant Go exporté : MixedCaps, sigles en majuscules", `[A-Z][A-Za-z0-9]*`, 0, "CommandeID", "Effective Go, Go Code Review Comments"),
	c("go.erreur", "variable d'erreur Go : Err<Nom>", `Err[A-Z][A-Za-z0-9]*`, 0, "ErrRuptureDeStock", "Go Code Review Comments"),
	c("go.fichier", "fichier Go : snake_case.go, _test.go pour les tests", snake+`\.go`, 0, "ligne_commande_test.go", "usage de la bibliothèque standard"),
	c("env.variable", "variable d'environnement : SCREAMING_SNAKE_CASE", screaming, 0, "DATABASE_URL", "POSIX (lettres, chiffres, soulignement)"),
	c("k8s.nom", "nom Kubernetes (label DNS-1123) : minuscules et tirets, 63 au plus", `[a-z0-9]([-a-z0-9]*[a-z0-9])?`, 63, "boutique-api", "Kubernetes"),
	c("image.depot", "dépôt d'image de conteneur : composants en minuscules", composantImage+`(/`+composantImage+`)*`, 0, "laurentpoirierfr/boutique-api", "OCI Distribution, grammaire des références"),
	c("image.tag", "tag d'image de conteneur", `[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}`, 0, "v1.4.0", "OCI Distribution"),
	c("prometheus.metrique", "métrique Prometheus : snake_case, unité de base en suffixe, _total pour un compteur", snake+`_(total|seconds|bytes|ratio|info)`, 0, "boutique_commandes_payees_total", "Prometheus, bonnes pratiques de nommage"),
	c("semver", "version : SemVer 2.0.0", semver, 0, "1.4.0-rc.1", "semver.org"),
	c("git.tag", "tag git de version : v + SemVer", `v`+semver, 0, "v0.12.0", "usage, git flow"),
	c("git.branche", "branche git flow : feature/ ou bugfix/ en kebab-case, release/ ou hotfix/ + version", `(feature|bugfix)/`+kebab+`|(release|hotfix)/v\d+\.\d+\.\d+`, 0, "feature/evolution-api", "git flow"),
	c("git.commit", "titre de commit Conventional Commits", `(feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert)(\([a-z0-9-]+\))?!?: \S.*`, 72, "feat(commande): ajoute la devise", "Conventional Commits 1.0.0"),
	c("s3.bucket", "compartiment S3 : minuscules, chiffres, points, tirets, 3 à 63", `[a-z0-9][a-z0-9.-]{1,61}[a-z0-9]`, 63, "boutique-factures-prod", "AWS S3"),
}

// Conventions renvoie les conventions, triées par clé.
func Conventions() []Convention {
	s := slices.Clone(conventions)
	slices.SortFunc(s, func(a, b Convention) int { return strings.Compare(a.Cle, b.Cle) })
	return s
}

// Verifier renvoie une erreur si nom ne respecte pas la convention cle.
func Verifier(cle, nom string) error {
	i := slices.IndexFunc(conventions, func(c Convention) bool { return c.Cle == cle })
	if i < 0 {
		return fmt.Errorf("convention inconnue : %q", cle)
	}
	c := conventions[i]
	if c.LongueurMax > 0 && len(nom) > c.LongueurMax {
		return fmt.Errorf("%s : %q dépasse %d octets", cle, nom, c.LongueurMax)
	}
	if !c.Regle.MatchString(nom) {
		return fmt.Errorf("%s : %q ne respecte pas « %s » (exemple : %s)", cle, nom, c.Description, c.Exemple)
	}
	return nil
}
