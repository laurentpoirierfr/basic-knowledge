// Démonstration du chapitre II.4 : ce qui casse un client d'API.
//
// Un client a été écrit pour la réponse de GET /commandes/{id} en version 1.
// Le serveur évolue de plusieurs façons ; le programme fait lire chaque
// nouvelle réponse par deux clients :
//
//   - un client tolérant (encoding/json par défaut : les champs inconnus sont
//     ignorés) ;
//   - un client strict (DisallowUnknownFields : tout champ inconnu est une erreur).
//
// Il montre ce qui échoue bruyamment, et surtout ce qui casse en silence.
//
//	go run .
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// Commande est ce que le client attend, écrit pour la version 1 de l'API.
type Commande struct {
	ID           string `json:"id"`
	Statut       string `json:"statut"`
	MontantCents int    `json:"montant_centimes"`
	Livraison    string `json:"livraison"`
}

// libelleStatut est le code du client qui affiche le statut.
func libelleStatut(s string) string {
	switch s {
	case "PAYEE":
		return "payée"
	case "EXPEDIEE":
		return "expédiée"
	case "LIVREE":
		return "livrée"
	default:
		return "« " + s + " » : statut inconnu"
	}
}

type changement struct {
	nom     string
	reponse string
	nature  string // ce qu'en dit la page II.4.1
}

func lire(reponse string, strict bool) (Commande, error) {
	var c Commande
	d := json.NewDecoder(strings.NewReader(reponse))
	if strict {
		d.DisallowUnknownFields()
	}
	err := d.Decode(&c)
	return c, err
}

func resume(c Commande, err error) string {
	if err != nil {
		msg := err.Error()
		if i := strings.Index(msg, "json: "); i >= 0 {
			msg = msg[i+6:]
		}
		return "ERREUR : " + msg
	}
	return fmt.Sprintf("%d centimes, %s, livraison « %s »", c.MontantCents, libelleStatut(c.Statut), c.Livraison)
}

func main() {
	v1 := `{"id": "c42", "statut": "PAYEE", "montant_centimes": 3990, "livraison": "Lyon"}`
	changements := []changement{
		{"0. réponse de la version 1", v1, "référence"},
		{"1. ajouter un champ", `{"id": "c42", "statut": "PAYEE", "montant_centimes": 3990, "livraison": "Lyon", "devise": "EUR"}`, "compatible"},
		{"2. retirer un champ", `{"id": "c42", "statut": "PAYEE", "montant_centimes": 3990}`, "incompatible, silencieux"},
		{"3. renommer un champ", `{"id": "c42", "statut": "PAYEE", "montant": 3990, "livraison": "Lyon"}`, "incompatible, silencieux"},
		{"4. changer le type d'un champ", `{"id": "c42", "statut": "PAYEE", "montant_centimes": "39.90", "livraison": "Lyon"}`, "incompatible"},
		{"5. ajouter une valeur à une énumération", `{"id": "c42", "statut": "REMBOURSEE", "montant_centimes": 3990, "livraison": "Lyon"}`, "incompatible pour qui énumère"},
		{"6. changer le sens d'un champ", `{"id": "c42", "statut": "PAYEE", "montant_centimes": 39, "livraison": "Lyon"}`, "incompatible, invisible"},
	}
	for _, ch := range changements {
		fmt.Printf("\n=== %s (%s)\n", ch.nom, ch.nature)
		var b bytes.Buffer
		json.Compact(&b, []byte(ch.reponse))
		fmt.Printf("réponse         : %s\n", b.String())
		fmt.Printf("client tolérant : %s\n", resume(lire(ch.reponse, false)))
		fmt.Printf("client strict   : %s\n", resume(lire(ch.reponse, true)))
	}
	fmt.Println("\n(6 : le serveur envoie désormais des euros entiers, 39 pour 39,00 €, au lieu de centimes.)")
}
