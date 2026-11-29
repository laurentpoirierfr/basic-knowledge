---
title: "III.6.3 Les pièges"
weight: 3
---

# III.6.3 Les pièges

## Un JWT se lit sans clé

Un JWT (*JSON Web Token*, RFC 7519) est fait de trois segments en base64url : un en-tête, un contenu, une signature.

![Anatomie d'un JWT : un en-tête et un contenu lisibles par tous, et une signature qui prouve l'émetteur](jwt.svg)

```text
=== 1. Un JWT se lit sans clé : il est signé, pas chiffré
en-tête  : {"alg":"ES256","typ":"JWT"}
contenu  : {"scope":"commandes:lire","iss":"https://auth.boutique.example","sub":"ana","aud":["api-commandes"],"exp":1795957200,"iat":1795953300}
signature : 64 octets (ECDSA P-256), différente à chaque émission
```

Le contenu est **lisible par quiconque tient le jeton** : on n'y met ni mot de passe, ni donnée personnelle superflue. La signature prouve seulement que le serveur d'autorisation l'a émis tel quel. Encore faut-il la vérifier correctement.

## Six jetons, deux vérificateurs

La démonstration présente six jetons à deux vérificateurs. Le **naïf** reproduit le comportement de bibliothèques JWT d'il y a quelques années : il fait confiance à l'algorithme annoncé par l'en-tête du jeton, utilise la clé qu'on lui donne quel que soit cet algorithme, et ne regarde ni l'expiration, ni l'audience. Le **correct** utilise la bibliothèque `golang-jwt` avec des options explicites.

```text
=== 2. Six jetons, deux vérificateurs
jeton présenté                         | vérificateur naïf      | vérificateur correct
jeton valide d'Ana                     | accepté, sub = ana     | accepté, sub = ana
contenu modifié : sub = bob            | refusé                 | refusé : signature invalide
alg none, sans signature, sub = bob    | ACCEPTÉ, sub = bob     | refusé : algorithme non autorisé
alg HS256 signé avec la clé publique   | ACCEPTÉ, sub = bob     | refusé : algorithme non autorisé
jeton d'Ana expiré depuis 1 h          | ACCEPTÉ, sub = ana     | refusé : jeton expiré
jeton d'Ana pour l'api-paiement        | ACCEPTÉ, sub = ana     | refusé : audience incorrecte
```

- **`alg: none`** : la norme prévoit des jetons non signés. Un vérificateur qui lit l'algorithme dans le jeton accepte n'importe quel contenu.
- **La confusion d'algorithme** : le serveur signe en ES256, avec une clé privée, et l'API vérifie avec la clé publique, que tout le monde peut connaître. L'attaquant annonce HS256, un algorithme symétrique, et signe avec… la clé publique. Le vérificateur naïf utilise cette même clé comme secret HMAC, et la signature est valide.
- **L'expiration et l'audience** : un jeton volé, ou un jeton émis pour une autre API, ouvre la porte si l'API ne vérifie pas `exp` et `aud`. L'audience compte autant que la signature : un jeton pour l'API de paiement, présenté à l'API commandes, doit être refusé.

Le vérificateur correct tient en quelques lignes, à condition de tout imposer :

```go
_, err := jwt.ParseWithClaims(jeton, &r,
	func(*jwt.Token) (any, error) { return clePublique, nil },
	jwt.WithValidMethods([]string{"ES256"}), // l'algorithme vient de nous, pas du jeton
	jwt.WithIssuer(emetteur),
	jwt.WithAudience(audience),
	jwt.WithExpirationRequired(),
)
```

En production, la clé publique ne s'écrit pas en dur : on la lit dans le document JWKS publié par le fournisseur d'identité (adresse donnée par sa découverte OIDC), on la met en cache, et on la relit quand un jeton porte un identifiant de clé (`kid`) inconnu : c'est ainsi que se passe la rotation des clés.

## L'autorisation au niveau de l'objet

Le jeton est parfait, et pourtant :

```text
=== 3. Ana, authentifiée, demande la commande c2 de Bob
API qui vérifie seulement le jeton     : 200 {"id":"c2","client":"bob","totalCentimes":12900}
API qui vérifie aussi le propriétaire  : 404 commande introuvable
la même API, pour sa commande c1       : 200 {"id":"c1","client":"ana","totalCentimes":4990}
```

Ana a changé `c1` en `c2` dans l'URL. La première API vérifie qu'elle est authentifiée, et lui donne la commande de Bob. C'est la faille la plus répandue des API : le classement OWASP des risques des API la place en tête, sous le nom de *Broken Object Level Authorization* (BOLA). Aucune bibliothèque ne la corrige : seule l'application sait à qui appartient une commande.

```go
c, ok := commandes[r.PathValue("id")]
if !ok || (verifierProprietaire && c.Client != sujet) {
	// 404 plutôt que 403 : ne pas révéler que la commande existe.
	http.Error(w, "commande introuvable", http.StatusNotFound)
	return
}
```

La règle : **chaque accès à une ressource vérifie que l'identité du jeton y a droit**, dans la requête elle-même (`WHERE id = $1 AND client = $2`) ou juste après. Des identifiants imprévisibles, comme des UUID ([chapitre I.2](../../../donnees/choix-cle/)), rendent la faille plus difficile à exploiter, mais ne la corrigent pas.

## La défense en profondeur dans PostgreSQL

Une vérification oubliée dans une seule route suffit à ouvrir la faille. PostgreSQL peut ajouter un second filet : la **sécurité au niveau des lignes** (*row level security*, RLS). Extrait de [`exemples/authentification/schema.sql`](https://github.com/laurentpoirierfr/basic-knowledge/blob/main/exemples/authentification/schema.sql), chargé par `//go:embed` :

```sql
ALTER TABLE commande ENABLE ROW LEVEL SECURITY;

-- Une ligne n'est visible que si son client est celui de la transaction.
-- Sans client déclaré, current_setting renvoie NULL : aucune ligne.
CREATE POLICY commande_du_client ON commande
  FOR SELECT TO app
  USING (client = current_setting('app.client', true));
```

L'application se connecte avec le rôle `app`, et déclare au début de chaque transaction le client tiré du jeton vérifié : `SELECT set_config('app.client', $1, true)`. Le dernier argument limite la valeur à la transaction, pour qu'elle ne survive pas dans une connexion réutilisée du pool. Puis elle exécute une requête qui **oublie** le filtre :

```text
=== 4. Sécurité au niveau des lignes (RLS) de PostgreSQL
SELECT id FROM commande, sans WHERE, pour ana : c1, c3
la même requête, pour bob                    : c2
la même requête, sans client déclaré         : aucune ligne
```

PostgreSQL ajoute la condition de la politique à toute requête du rôle `app`. Sans client déclaré, il ne renvoie rien : en cas d'oubli, la politique ferme au lieu d'ouvrir. Deux précautions. Les politiques ne s'appliquent ni aux superutilisateurs, ni aux rôles dotés de `BYPASSRLS`, ni au propriétaire de la table, sauf si la table est en `FORCE ROW LEVEL SECURITY` : l'application se connecte donc avec un rôle dédié, comme `app` ici. Et la RLS est un **second** filet : la vérification dans l'API reste la règle.

## La démonstration

Le script [`exemples/authentification/demo.sh`](https://github.com/laurentpoirierfr/basic-knowledge/tree/main/exemples/authentification) émet et vérifie les jetons en Go, joue les requêtes HTTP, puis démarre PostgreSQL 18 pour la sécurité au niveau des lignes. La clé de signature est tirée à chaque exécution, mais rien de ce qui est affiché n'en dépend : deux exécutions successives ont donné une sortie identique. Sortie complète : [`resultats.txt`](https://github.com/laurentpoirierfr/basic-knowledge/blob/main/exemples/authentification/resultats.txt).

## Ce qu'il faut retenir du chapitre

- **Authentifier n'est pas autoriser** : `401` pour « qui es-tu ? », `403` ou `404` pour « tu n'as pas le droit ».
- **Déléguer l'authentification** à un fournisseur d'identité, avec OpenID Connect et le flux par code d'autorisation avec **PKCE**.
- **Des jetons d'accès courts**, renouvelés par un jeton de rafraîchissement révocable ; le jeton d'identité est pour le client, pas pour l'API.
- **Vérifier un JWT, c'est tout imposer** : l'algorithme, l'émetteur, l'audience, l'expiration. Un JWT se lit sans clé : rien de secret dedans.
- **Vérifier le propriétaire de chaque objet** : c'est la faille la plus répandue des API, et aucune bibliothèque ne la corrige. La sécurité au niveau des lignes de PostgreSQL ajoute un second filet.
