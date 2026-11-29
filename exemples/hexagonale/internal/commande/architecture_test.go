package commande_test

import (
	"os/exec"
	"strings"
	"testing"
)

// TestLeDomaineNImporteQueLaBibliothequeStandard fait respecter le sens des
// dépendances : le domaine ne dépend d'aucun adaptateur, ni d'aucune
// bibliothèque externe (pgx, routeur HTTP…). Une importation de trop, et
// le test échoue.
func TestLeDomaineNImporteQueLaBibliothequeStandard(t *testing.T) {
	sortie, err := exec.Command("go", "list", "-deps",
		"-f", "{{if not .Standard}}{{.ImportPath}}{{end}}", ".").Output()
	if err != nil {
		t.Fatal(err)
	}
	for dep := range strings.FieldsSeq(string(sortie)) {
		if !strings.HasSuffix(dep, "/internal/commande") {
			t.Errorf("le domaine dépend de %s", dep)
		}
	}
}
