package nommage

import (
	"fmt"
	"strings"
	"testing"
)

// Pour chaque convention, des noms qui doivent passer et des noms qui doivent
// être refusés, avec la raison.
var cas = map[string]struct{ bons, mauvais []string }{
	"sql.table":            {[]string{"commande", "ligne_commande", "produit2"}, []string{"Commande", "ligneCommande", "ligne-commande", "_commande", "commande_", "ligne__commande", strings.Repeat("a", 64)}},
	"sql.colonne":          {[]string{"prix_unitaire", "id", "cree_le"}, []string{"prixUnitaire", "Prix", "1prix", "prix unitaire"}},
	"sql.cle_etrangere":    {[]string{"commande_id", "client_id"}, []string{"commande", "idCommande", "commande_fk"}},
	"sql.contrainte_index": {[]string{"commande_pkey", "commande_client_id_fkey", "client_email_key", "commande_passee_le_idx", "produit_prix_check", "creneau_periode_excl", "commande_id_not_null"}, []string{"pk_commande", "idx_commande_date", "commande_index"}},
	"sql.migration":        {[]string{"000004_ajouter_ean.up.sql", "20261129101500_creer_commande.down.sql"}, []string{"4_ajouter_ean.up.sql", "000004-ajouter-ean.up.sql", "000004_ajouter_ean.sql"}},
	"http.chemin":          {[]string{"/commandes", "/commandes/{commandeId}/lignes", "/points-relais"}, []string{"/Commandes", "/commandes/{commande_id}", "/points_relais", "commandes", "/commandes/"}},
	"http.parametre":       {[]string{"dateDebut", "limite"}, []string{"date_debut", "DateDebut", "date-debut"}},
	"http.entete":          {[]string{"Idempotency-Key", "Retry-After", "X-Correlation-Id"}, []string{"idempotency-key", "IDEMPOTENCY_KEY", "Idempotency_Key"}},
	"json.champ":           {[]string{"montantCentimes", "id", "adresseLivraison"}, []string{"montant_centimes", "MontantCentimes", "commandeID"}},
	"json.champ_snake":     {[]string{"montant_centimes", "id"}, []string{"montantCentimes"}},
	"xml.element":          {[]string{"LigneCommande", "Commande"}, []string{"ligneCommande", "ligne_commande", "LIGNE"}},
	"xml.attribut":         {[]string{"devise", "codePays"}, []string{"Devise", "code_pays"}},
	"proto.paquet":         {[]string{"boutique.v1", "boutique.commande.v1"}, []string{"boutique", "Boutique.v1", "boutique.commande_v1"}},
	"proto.message":        {[]string{"CommandePayee", "LigneDeCommande"}, []string{"commandePayee", "Commande_Payee"}},
	"proto.champ":          {[]string{"montant_centimes", "id"}, []string{"montantCentimes"}},
	"proto.valeur_enum":    {[]string{"STATUT_COMMANDE_PAYEE", "STATUT_COMMANDE_UNSPECIFIED"}, []string{"Payee", "statut_payee"}},
	"graphql.type":         {[]string{"LigneDeCommande"}, []string{"ligneDeCommande"}},
	"graphql.champ":        {[]string{"prixUnitaire", "lignes"}, []string{"prix_unitaire", "PrixUnitaire"}},
	"graphql.valeur_enum":  {[]string{"EN_ATTENTE", "PAYEE"}, []string{"EnAttente", "en_attente"}},
	"evenement.type":       {[]string{"CommandePayee", "ColisExpedie"}, []string{"commande_payee", "commandePayee"}},
	"message.sujet":        {[]string{"boutique.commande.payee", "boutique.points-relais.ouvert"}, []string{"boutique", "Boutique.Commande", "boutique/commande/payee", "boutique..payee"}},
	"go.paquet":            {[]string{"catalogue", "db", "v2"}, []string{"Catalogue", "mon_paquet", "mon-paquet"}},
	"go.exporte":           {[]string{"CommandeID", "Payer", "HTTPClient"}, []string{"commandeID", "Commande_ID"}},
	"go.erreur":            {[]string{"ErrRuptureDeStock", "ErrNotFound"}, []string{"ErreurRupture", "errRupture", "Err"}},
	"go.fichier":           {[]string{"commande.go", "ligne_commande_test.go"}, []string{"LigneCommande.go", "ligne-commande.go", "commande.GO"}},
	"env.variable":         {[]string{"DATABASE_URL", "PORT", "OTEL_SERVICE_NAME"}, []string{"database_url", "Database-Url", "1PORT"}},
	"k8s.nom":              {[]string{"boutique-api", "pg18", "a"}, []string{"Boutique-API", "boutique_api", "-boutique", "boutique-", strings.Repeat("a", 64)}},
	"image.depot":          {[]string{"laurentpoirierfr/boutique-api", "library/postgres", "sqlc/sqlc"}, []string{"LaurentPoirier/boutique", "boutique-", "/boutique"}},
	"image.tag":            {[]string{"v1.4.0", "18", "latest", "1.31.1"}, []string{".v1", "-rc", "tag avec espace"}},
	"prometheus.metrique":  {[]string{"boutique_commandes_payees_total", "http_request_duration_seconds", "boutique_cache_hit_ratio"}, []string{"boutique_commandes_payees", "boutiqueCommandesTotal", "http_request_duration_ms"}},
	"semver":               {[]string{"1.4.0", "0.12.0", "1.4.0-rc.1", "1.4.0+20261129"}, []string{"v1.4.0", "1.4", "01.4.0", "1.4.0-"}},
	"git.tag":              {[]string{"v0.12.0", "v1.0.0-beta.2"}, []string{"0.12.0", "v0.12", "version-1"}},
	"git.branche":          {[]string{"feature/evolution-api", "bugfix/ordre-menu", "release/v0.12.0", "hotfix/v0.11.1"}, []string{"feature/EvolutionApi", "feature/evolution_api", "release/0.12", "ma-branche"}},
	"git.commit":           {[]string{"feat(commande): ajoute la devise", "fix: corrige l'ordre du menu", "feat!: retire le champ montant"}, []string{"Ajoute la devise", "feat : ajoute la devise", "feature: ajoute la devise", "feat(Commande): x", "feat: " + strings.Repeat("x", 70)}},
	"s3.bucket":            {[]string{"boutique-factures-prod", "abc"}, []string{"ab", "Boutique-Factures", "boutique_factures", "-boutique"}},
}

func TestConventions(t *testing.T) {
	for _, c := range Conventions() {
		cas, ok := cas[c.Cle]
		if !ok {
			t.Errorf("%s : aucun cas de test", c.Cle)
			continue
		}
		if err := Verifier(c.Cle, c.Exemple); err != nil {
			t.Errorf("l'exemple de la convention est refusé : %v", err)
		}
		for _, nom := range cas.bons {
			if err := Verifier(c.Cle, nom); err != nil {
				t.Errorf("devrait passer : %v", err)
			}
		}
		for _, nom := range cas.mauvais {
			if Verifier(c.Cle, nom) == nil {
				t.Errorf("%s : %q devrait être refusé", c.Cle, nom)
			}
		}
	}
}

func TestConventionInconnue(t *testing.T) {
	if Verifier("sql.inconnue", "x") == nil {
		t.Fatal("une convention inconnue doit être une erreur")
	}
}

func ExampleVerifier() {
	fmt.Println(Verifier("sql.colonne", "prix_unitaire"))
	fmt.Println(Verifier("sql.colonne", "prixUnitaire"))
	fmt.Println(Verifier("k8s.nom", "Boutique-API"))
	// Output:
	// <nil>
	// sql.colonne : "prixUnitaire" ne respecte pas « colonne : snake_case » (exemple : prix_unitaire)
	// k8s.nom : "Boutique-API" ne respecte pas « nom Kubernetes (label DNS-1123) : minuscules et tirets, 63 au plus » (exemple : boutique-api)
}
