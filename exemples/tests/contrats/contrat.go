// Package contrats lit les contrats entre consommateur et fournisseur, et
// vérifie qu'une réponse les respecte. C'est une version minimale de ce que
// font des outils comme Pact.
//
// Le contrat est écrit par le consommateur : il ne liste que les champs dont
// il se sert. Le fournisseur peut en ajouter d'autres sans rien casser ; il ne
// peut pas retirer, renommer ou changer ceux-là.
package contrats

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed boutique-paiement.json
var boutiquePaiement []byte

type Contrat struct {
	Consommateur, Fournisseur string
	Interactions              []Interaction
}

type Interaction struct {
	Description string
	Requete     struct {
		Methode, Chemin string
		Corps           map[string]any
	}
	Reponse struct {
		Statut int
		Corps  map[string]any
	}
}

// BoutiquePaiement renvoie le contrat de la boutique envers le paiement.
func BoutiquePaiement() Contrat {
	var c Contrat
	if err := json.Unmarshal(boutiquePaiement, &c); err != nil {
		panic(err)
	}
	return c
}

// Verifier compare une réponse réelle à celle du contrat. "<texte>" accepte
// n'importe quelle chaîne non vide ; les champs en plus sont tolérés.
func (i Interaction) Verifier(statut int, corps map[string]any) []string {
	var ecarts []string
	if statut != i.Reponse.Statut {
		ecarts = append(ecarts, fmt.Sprintf("statut HTTP %d, attendu %d", statut, i.Reponse.Statut))
	}
	for cle, attendu := range i.Reponse.Corps {
		obtenu, present := corps[cle]
		switch {
		case !present:
			ecarts = append(ecarts, fmt.Sprintf("champ %q absent", cle))
		case attendu == "<texte>":
			if s, ok := obtenu.(string); !ok || s == "" {
				ecarts = append(ecarts, fmt.Sprintf("champ %q : %v, attendu un texte", cle, obtenu))
			}
		case fmt.Sprint(obtenu) != fmt.Sprint(attendu):
			ecarts = append(ecarts, fmt.Sprintf("champ %q : %v, attendu %v", cle, obtenu, attendu))
		}
	}
	return ecarts
}
