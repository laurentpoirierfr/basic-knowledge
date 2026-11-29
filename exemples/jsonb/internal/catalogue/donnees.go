// Package catalogue décrit le document jsonb d'un produit.
package catalogue

// Donnees est le contenu de la colonne produit.data. pgx la convertit en JSON
// à l'écriture et la décode à la lecture : la base ne voit qu'un document.
type Donnees struct {
	Libelle          string         `json:"libelle"`
	Categorie        string         `json:"categorie"`
	PrixCentimes     int            `json:"prix_centimes"`
	EAN              string         `json:"ean,omitempty"`
	Etiquettes       []string       `json:"etiquettes,omitempty"`
	Caracteristiques map[string]any `json:"caracteristiques,omitempty"`
}
