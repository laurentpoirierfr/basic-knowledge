package commande

import (
	"errors"
	"testing"
)

// Un test piloté par table : un cas par ligne, dont les cas limites.
func TestCalculer(t *testing.T) {
	casque := Ligne{"casque", 1, 4990}
	cas := []struct {
		nom     string
		lignes  []Ligne
		code    string
		attendu Total
		err     error
	}{
		{"sous le franco", []Ligne{casque}, "", Total{4990, 0, 490, 5480}, nil},
		{"pile au franco", []Ligne{{"clavier", 1, 5000}}, "", Total{5000, 0, 0, 5000}, nil},
		{"au-dessus du franco", []Ligne{{"casque", 2, 4990}}, "", Total{9980, 0, 0, 9980}, nil},
		{"la remise fait repasser sous le franco", []Ligne{{"clavier", 1, 5400}}, "BIENVENUE10", Total{5400, 540, 490, 5350}, nil},
		{"remise arrondie au centime inférieur", []Ligne{{"stylo", 1, 999}}, "BIENVENUE10", Total{999, 99, 490, 1390}, nil},
		{"code inconnu", []Ligne{casque}, "GRATUIT", Total{}, ErrCodeInconnu},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			obtenu, err := Calculer(c.lignes, c.code)
			if !errors.Is(err, c.err) {
				t.Fatalf("erreur %v, attendu %v", err, c.err)
			}
			if obtenu != c.attendu {
				t.Errorf("obtenu %+v, attendu %+v", obtenu, c.attendu)
			}
		})
	}
}
