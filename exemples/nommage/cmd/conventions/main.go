// Liste les conventions de nommage de l'annexe B, ou vérifie des noms.
//
//	go run ./cmd/conventions                          liste les conventions
//	go run ./cmd/conventions sql.colonne prixUnitaire vérifie un ou plusieurs noms
package main

import (
	"fmt"
	"os"

	"github.com/laurentpoirierfr/basic-knowledge/exemples/nommage"
)

func main() {
	if len(os.Args) > 2 {
		code := 0
		for _, nom := range os.Args[2:] {
			if err := nommage.Verifier(os.Args[1], nom); err != nil {
				fmt.Println("✗", err)
				code = 1
			} else {
				fmt.Printf("✓ %s : %q\n", os.Args[1], nom)
			}
		}
		os.Exit(code)
	}
	for _, c := range nommage.Conventions() {
		fmt.Printf("%-22s %-28s %s\n", c.Cle, c.Exemple, c.Regle)
	}
}
