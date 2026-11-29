package nommage

import (
	"strings"
	"unicode"
)

// Mots découpe un nom en mots, quelle que soit sa convention d'origine :
// LigneDeCommande, ligne_de_commande, ligne-de-commande, ligneDeCommande et
// LIGNE_DE_COMMANDE donnent tous [ligne de commande]. Un sigle en majuscules
// reste un mot : CommandeID donne [commande id], HTTPClient donne [http client].
func Mots(nom string) []string {
	var mots []string
	var courant []rune
	r := []rune(nom)
	couper := func() {
		if len(courant) > 0 {
			mots = append(mots, strings.ToLower(string(courant)))
			courant = nil
		}
	}
	for i, c := range r {
		switch {
		case c == '_' || c == '-' || c == ' ' || c == '.':
			couper()
			continue
		case unicode.IsUpper(c) && i > 0:
			precedent := r[i-1]
			suivantMinuscule := i+1 < len(r) && unicode.IsLower(r[i+1])
			// Nouveau mot : après une minuscule ou un chiffre (ligneDe), ou à la fin
			// d'un sigle suivi d'un mot (HTTPClient : le C de Client).
			if unicode.IsLower(precedent) || unicode.IsDigit(precedent) ||
				(unicode.IsUpper(precedent) && suivantMinuscule) {
				couper()
			}
		}
		courant = append(courant, c)
	}
	couper()
	return mots
}

func majusculeInitiale(m string) string {
	r := []rune(m)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// VersSnake donne ligne_de_commande (tables et colonnes SQL, champs Protobuf).
func VersSnake(nom string) string { return strings.Join(Mots(nom), "_") }

// VersKebab donne ligne-de-commande (segments d'URL, noms Kubernetes).
func VersKebab(nom string) string { return strings.Join(Mots(nom), "-") }

// VersScreaming donne LIGNE_DE_COMMANDE (constantes, valeurs d'énumération).
func VersScreaming(nom string) string { return strings.ToUpper(VersSnake(nom)) }

// VersPascal donne LigneDeCommande (classes, types, messages, événements).
func VersPascal(nom string) string {
	var b strings.Builder
	for _, m := range Mots(nom) {
		b.WriteString(majusculeInitiale(m))
	}
	return b.String()
}

// VersCamel donne ligneDeCommande (attributs, champs JSON, paramètres de requête).
func VersCamel(nom string) string {
	p := VersPascal(nom)
	if p == "" {
		return p
	}
	r := []rune(p)
	r[0] = unicode.ToLower(r[0])
	return string(r)
}
