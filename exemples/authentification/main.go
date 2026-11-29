// Démonstration du chapitre III.6 : authentification et autorisation.
//
//  1. Un JWT se lit sans clé : il est signé, pas chiffré.
//  2. Six jetons présentés à un vérificateur naïf et à un vérificateur correct.
//  3. L'autorisation au niveau de l'objet : Ana demande la commande de Bob.
//  4. La sécurité au niveau des lignes de PostgreSQL, en défense en profondeur.
package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
)

// schemaSQL crée la table commande et sa politique RLS (schema.sql).
//
//go:embed schema.sql
var schemaSQL string

const (
	emetteur = "https://auth.boutique.example"
	audience = "api-commandes"
)

// L'horloge est fixe : les dates des jetons sont les mêmes à chaque exécution.
var maintenant = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

// Revendications est le contenu du jeton d'accès.
type Revendications struct {
	Scope string `json:"scope"`
	jwt.RegisteredClaims
}

// --- Le serveur d'autorisation : il signe avec sa clé privée ----------------

var (
	clePrivee, _ = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	clePublique  = &clePrivee.PublicKey
	// La clé publique, telle que l'API la reçoit : un texte PEM.
	clePubliquePEM = func() []byte {
		der, _ := x509.MarshalPKIXPublicKey(clePublique)
		return pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})
	}()
)

func emettre(sujet, aud string, expire time.Time) string {
	r := Revendications{Scope: "commandes:lire", RegisteredClaims: jwt.RegisteredClaims{
		Issuer: emetteur, Subject: sujet, Audience: jwt.ClaimStrings{aud},
		IssuedAt: jwt.NewNumericDate(maintenant.Add(-5 * time.Minute)), ExpiresAt: jwt.NewNumericDate(expire),
	}}
	jeton, err := jwt.NewWithClaims(jwt.SigningMethodES256, r).SignedString(clePrivee)
	if err != nil {
		log.Fatal(err)
	}
	return jeton
}

// --- Les jetons d'un attaquant ----------------------------------------------

var b64 = base64.RawURLEncoding

func segment(v any) string {
	j, _ := json.Marshal(v)
	return b64.EncodeToString(j)
}

// changerSujet garde l'en-tête et la signature d'un jeton valide, et remplace
// son contenu.
func changerSujet(jeton, sujet string) string {
	p := strings.Split(jeton, ".")
	var contenu map[string]any
	brut, _ := b64.DecodeString(p[1])
	json.Unmarshal(brut, &contenu)
	contenu["sub"] = sujet
	return p[0] + "." + segment(contenu) + "." + p[2]
}

func contenuBob() map[string]any {
	return map[string]any{"iss": emetteur, "sub": "bob", "aud": audience,
		"exp": maintenant.Add(time.Hour).Unix(), "scope": "commandes:lire"}
}

// sansSignature : l'en-tête annonce "alg": "none".
func sansSignature() string {
	return segment(map[string]string{"alg": "none", "typ": "JWT"}) + "." + segment(contenuBob()) + "."
}

// confusionAlgorithme : l'en-tête annonce HS256, une signature symétrique, et
// l'attaquant signe avec la clé publique du serveur, que tout le monde connaît.
func confusionAlgorithme() string {
	debut := segment(map[string]string{"alg": "HS256", "typ": "JWT"}) + "." + segment(contenuBob())
	mac := hmac.New(sha256.New, clePubliquePEM)
	mac.Write([]byte(debut))
	return debut + "." + b64.EncodeToString(mac.Sum(nil))
}

// --- Le vérificateur naïf ---------------------------------------------------

// verifierNaif fait confiance à l'algorithme annoncé par le jeton, utilise la
// clé qu'on lui donne quel que soit l'algorithme, et ne lit ni exp, ni aud.
// C'est le comportement de bibliothèques JWT anciennes, corrigé depuis.
func verifierNaif(jeton string, cle []byte) (string, error) {
	p := strings.Split(jeton, ".")
	if len(p) != 3 {
		return "", errors.New("format invalide")
	}
	var entete struct{ Alg string }
	brut, _ := b64.DecodeString(p[0])
	json.Unmarshal(brut, &entete)
	signature, _ := b64.DecodeString(p[2])
	debut := []byte(p[0] + "." + p[1])
	switch entete.Alg {
	case "none":
		// rien à vérifier
	case "HS256":
		mac := hmac.New(sha256.New, cle)
		mac.Write(debut)
		if !hmac.Equal(mac.Sum(nil), signature) {
			return "", errors.New("signature invalide")
		}
	case "ES256":
		bloc, _ := pem.Decode(cle)
		pub, _ := x509.ParsePKIXPublicKey(bloc.Bytes)
		h := sha256.Sum256(debut)
		r, s := new(big.Int).SetBytes(signature[:32]), new(big.Int).SetBytes(signature[32:])
		if !ecdsa.Verify(pub.(*ecdsa.PublicKey), h[:], r, s) {
			return "", errors.New("signature invalide")
		}
	default:
		return "", errors.New("algorithme inconnu")
	}
	var contenu struct{ Sub string }
	brut, _ = b64.DecodeString(p[1])
	json.Unmarshal(brut, &contenu)
	return contenu.Sub, nil
}

// --- Le vérificateur correct ------------------------------------------------

// verifier impose l'algorithme attendu, l'émetteur, l'audience et la date
// d'expiration.
func verifier(jeton string) (string, error) {
	var r Revendications
	_, err := jwt.ParseWithClaims(jeton, &r,
		func(*jwt.Token) (any, error) { return clePublique, nil },
		jwt.WithValidMethods([]string{"ES256"}),
		jwt.WithIssuer(emetteur),
		jwt.WithAudience(audience),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(func() time.Time { return maintenant }),
	)
	if err != nil {
		return "", err
	}
	return r.Subject, nil
}

func raison(err error) string {
	switch {
	case strings.Contains(err.Error(), "signing method"):
		// WithValidMethods refuse l'algorithme annoncé avant toute vérification.
		return "algorithme non autorisé"
	case errors.Is(err, jwt.ErrTokenSignatureInvalid):
		return "signature invalide"
	case errors.Is(err, jwt.ErrTokenExpired):
		return "jeton expiré"
	case errors.Is(err, jwt.ErrTokenInvalidAudience):
		return "audience incorrecte"
	}
	return err.Error()
}

// --- 3. L'autorisation au niveau de l'objet ---------------------------------

type commande struct {
	ID     string `json:"id"`
	Client string `json:"client"`
	Total  int    `json:"totalCentimes"`
}

var commandes = map[string]commande{
	"c1": {"c1", "ana", 4990}, "c2": {"c2", "bob", 12900}, "c3": {"c3", "ana", 1990},
}

// api renvoie une commande. Si verifierProprietaire est faux, elle se contente
// d'un jeton valide.
func api(verifierProprietaire bool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /commandes/{id}", func(w http.ResponseWriter, r *http.Request) {
		sujet, err := verifier(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		if err != nil {
			http.Error(w, raison(err), http.StatusUnauthorized)
			return
		}
		c, ok := commandes[r.PathValue("id")]
		if !ok || (verifierProprietaire && c.Client != sujet) {
			// 404 plutôt que 403 : ne pas révéler que la commande existe.
			http.Error(w, "commande introuvable", http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(c)
	})
	return mux
}

func appeler(h http.Handler, chemin, jeton string) string {
	req := httptest.NewRequest("GET", chemin, nil)
	req.Header.Set("Authorization", "Bearer "+jeton)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return fmt.Sprintf("%d %s", rec.Code, strings.TrimSpace(rec.Body.String()))
}

// --- 4. La sécurité au niveau des lignes ------------------------------------

func rls(adminURL, appURL string) {
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		log.Fatal(err)
	}
	defer admin.Close(ctx)
	if _, err := admin.Exec(ctx, schemaSQL); err != nil {
		log.Fatal(err)
	}
	app, err := pgx.Connect(ctx, appURL)
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close(ctx)

	lister := func(client string) string {
		var ids []string
		err := pgx.BeginFunc(ctx, app, func(tx pgx.Tx) error {
			if client != "" {
				// Le client vient du jeton vérifié ; il ne vaut que pour cette transaction.
				if _, err := tx.Exec(ctx, `SELECT set_config('app.client', $1, true)`, client); err != nil {
					return err
				}
			}
			// La requête oublie le WHERE client = … : la politique le rajoute.
			lignes, err := tx.Query(ctx, `SELECT id FROM commande ORDER BY id`)
			if err != nil {
				return err
			}
			ids, err = pgx.CollectRows(lignes, pgx.RowTo[string])
			return err
		})
		if err != nil {
			log.Fatal(err)
		}
		if len(ids) == 0 {
			return "aucune ligne"
		}
		return strings.Join(ids, ", ")
	}
	fmt.Printf("SELECT id FROM commande, sans WHERE, pour ana : %s\n", lister("ana"))
	fmt.Printf("la même requête, pour bob                    : %s\n", lister("bob"))
	fmt.Printf("la même requête, sans client déclaré         : %s\n", lister(""))
}

func main() {
	valide := emettre("ana", audience, maintenant.Add(time.Hour))

	fmt.Println("=== 1. Un JWT se lit sans clé : il est signé, pas chiffré")
	p := strings.Split(valide, ".")
	for i, nom := range []string{"en-tête", "contenu"} {
		brut, _ := b64.DecodeString(p[i])
		fmt.Printf("%-8s : %s\n", nom, brut)
	}
	fmt.Printf("signature : %d octets (ECDSA P-256), différente à chaque émission\n", len(mustDecode(p[2])))

	fmt.Println("\n=== 2. Six jetons, deux vérificateurs")
	cas := []struct{ nom, jeton string }{
		{"jeton valide d'Ana", valide},
		{"contenu modifié : sub = bob", changerSujet(valide, "bob")},
		{"alg none, sans signature, sub = bob", sansSignature()},
		{"alg HS256 signé avec la clé publique", confusionAlgorithme()},
		{"jeton d'Ana expiré depuis 1 h", emettre("ana", audience, maintenant.Add(-time.Hour))},
		{"jeton d'Ana pour l'api-paiement", emettre("ana", "api-paiement", maintenant.Add(time.Hour))},
	}
	fmt.Printf("%-38s | %-22s | %s\n", "jeton présenté", "vérificateur naïf", "vérificateur correct")
	for _, c := range cas {
		correct, valide := "", false
		if sujet, err := verifier(c.jeton); err == nil {
			correct, valide = "accepté, sub = "+sujet, true
		} else {
			correct = "refusé : " + raison(err)
		}
		// En majuscules : le vérificateur naïf accepte un jeton qu'il devait refuser.
		naif := "refusé"
		if sujet, err := verifierNaif(c.jeton, clePubliquePEM); err == nil && valide {
			naif = "accepté, sub = " + sujet
		} else if err == nil {
			naif = "ACCEPTÉ, sub = " + sujet
		}
		fmt.Printf("%-38s | %-22s | %s\n", c.nom, naif, correct)
	}

	fmt.Println("\n=== 3. Ana, authentifiée, demande la commande c2 de Bob")
	fmt.Printf("API qui vérifie seulement le jeton     : %s\n", appeler(api(false), "/commandes/c2", valide))
	fmt.Printf("API qui vérifie aussi le propriétaire  : %s\n", appeler(api(true), "/commandes/c2", valide))
	fmt.Printf("la même API, pour sa commande c1       : %s\n", appeler(api(true), "/commandes/c1", valide))

	fmt.Println("\n=== 4. Sécurité au niveau des lignes (RLS) de PostgreSQL")
	rls(os.Getenv("ADMIN_URL"), os.Getenv("APP_URL"))
}

func mustDecode(s string) []byte {
	b, err := b64.DecodeString(s)
	if err != nil {
		log.Fatal(err)
	}
	return b
}
