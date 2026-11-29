package nommage

import (
	"fmt"
	"slices"
	"testing"
)

func TestMots(t *testing.T) {
	attendu := []string{"ligne", "de", "commande"}
	for _, nom := range []string{"LigneDeCommande", "ligneDeCommande", "ligne_de_commande",
		"ligne-de-commande", "LIGNE_DE_COMMANDE", "ligne de commande"} {
		if got := Mots(nom); !slices.Equal(got, attendu) {
			t.Errorf("Mots(%q) = %v, attendu %v", nom, got, attendu)
		}
	}
	for nom, attendu := range map[string][]string{
		"CommandeID":      {"commande", "id"},
		"HTTPClient":      {"http", "client"},
		"montantCentimes": {"montant", "centimes"},
		"PointRelais2":    {"point", "relais2"},
		"commande":        {"commande"},
	} {
		if got := Mots(nom); !slices.Equal(got, attendu) {
			t.Errorf("Mots(%q) = %v, attendu %v", nom, got, attendu)
		}
	}
}

func TestConversions(t *testing.T) {
	for _, c := range []struct{ nom, snake, kebab, camel, pascal, screaming string }{
		{"LigneDeCommande", "ligne_de_commande", "ligne-de-commande", "ligneDeCommande", "LigneDeCommande", "LIGNE_DE_COMMANDE"},
		{"prix_unitaire", "prix_unitaire", "prix-unitaire", "prixUnitaire", "PrixUnitaire", "PRIX_UNITAIRE"},
		{"point-relais", "point_relais", "point-relais", "pointRelais", "PointRelais", "POINT_RELAIS"},
		{"EN_ATTENTE", "en_attente", "en-attente", "enAttente", "EnAttente", "EN_ATTENTE"},
	} {
		if g := VersSnake(c.nom); g != c.snake {
			t.Errorf("VersSnake(%q) = %q", c.nom, g)
		}
		if g := VersKebab(c.nom); g != c.kebab {
			t.Errorf("VersKebab(%q) = %q", c.nom, g)
		}
		if g := VersCamel(c.nom); g != c.camel {
			t.Errorf("VersCamel(%q) = %q", c.nom, g)
		}
		if g := VersPascal(c.nom); g != c.pascal {
			t.Errorf("VersPascal(%q) = %q", c.nom, g)
		}
		if g := VersScreaming(c.nom); g != c.screaming {
			t.Errorf("VersScreaming(%q) = %q", c.nom, g)
		}
	}
}

// Chaque conversion produit un nom conforme à la convention qu'elle vise.
func TestConversionsConformes(t *testing.T) {
	for _, nom := range []string{"LigneDeCommande", "prix_unitaire", "point-relais", "CommandeID"} {
		for cle, nouveau := range map[string]string{
			"sql.colonne": VersSnake(nom), "json.champ": VersCamel(nom),
			"proto.message": VersPascal(nom), "graphql.valeur_enum": VersScreaming(nom), "k8s.nom": VersKebab(nom),
		} {
			if err := Verifier(cle, nouveau); err != nil {
				t.Errorf("%s depuis %q : %v", cle, nom, err)
			}
		}
	}
}

func ExampleVersSnake() {
	// Un attribut UML, dans chaque couche.
	fmt.Println(VersSnake("prixUnitaire"))    // colonne SQL
	fmt.Println(VersCamel("prixUnitaire"))    // champ JSON
	fmt.Println(VersPascal("prixUnitaire"))   // champ Go
	fmt.Println(VersKebab("LigneDeCommande")) // segment d'URL, avant le pluriel
	fmt.Println(VersScreaming("enAttente"))   // valeur d'énumération
	// Output:
	// prix_unitaire
	// prixUnitaire
	// PrixUnitaire
	// ligne-de-commande
	// EN_ATTENTE
}
