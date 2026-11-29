---
title: "II.5.2 Le format problem+json"
weight: 2
---

# II.5.2 Le format `problem+json`

Sans format commun, chaque API invente le sien : `{"error": "..."}`, `{"message": ..., "code": 42}`, `{"errors": [...]}`. Chaque client écrit alors un décodeur par API. La RFC 9457 (qui remplace la RFC 7807) définit un format standard, avec son type de média : `application/problem+json`.

## Les membres

```http
HTTP/1.1 409 Conflict
Content-Type: application/problem+json
```

```json
{
  "type": "https://api.boutique.example/problemes/rupture-de-stock",
  "title": "Rupture de stock",
  "status": 409,
  "detail": "Le produit p3 n'est plus disponible en quantité suffisante.",
  "instance": "/commandes",
  "correlationId": "req-04"
}
```

| Membre | Pour qui | Rôle |
|---|---|---|
| `type` | les programmes | une URI qui identifie le **type** de problème, stable dans le temps. Le client décide de sa réaction sur ce champ, jamais sur le texte. Elle peut pointer vers une page de documentation. |
| `title` | les humains | un résumé court du type, le même pour toutes les occurrences |
| `status` | les deux | le code HTTP, recopié pour les journaux et les intermédiaires qui l'auraient changé |
| `detail` | les humains | ce qui s'est passé **cette fois-ci**, en termes utiles au client |
| `instance` | le support | la requête ou l'occurrence concernée |
| membres d'extension | les deux | tout ce que le type du problème rend utile : ici `correlationId` |

Quand aucun type précis ne s'applique, `type` vaut `about:blank` : le problème n'est alors rien de plus que son code HTTP. C'est le cas du `500` de la démonstration.

## Une erreur par champ

Une requête invalide l'est souvent à plusieurs endroits à la fois. Les signaler tous en une réponse évite au client des allers-retours. Le champ fautif est désigné par un **pointeur JSON** (RFC 6901), qui marche aussi pour un champ imbriqué (`/lignes/2/quantite`) :

```text
=== 2. Requête invalide : deux champs en erreur
POST /commandes → 422 Unprocessable Entity
Content-Type: application/problem+json
{
  "type": "https://api.boutique.example/problemes/requete-invalide",
  "title": "La requête est invalide",
  "status": 422,
  "instance": "/commandes",
  "erreurs": [
    {
      "pointeur": "/quantite",
      "detail": "doit être au moins 1"
    },
    {
      "pointeur": "/produitId",
      "detail": "obligatoire"
    }
  ],
  "correlationId": "req-02"
}
```

La RFC 9457 donne elle-même un exemple de ce membre d'extension, en anglais (`errors`, `pointer`). Le nom des membres d'extension suit la convention des champs de l'API ([annexe B](../../../annexes/nommage/api-rest/)).

## Ce qui ne doit pas sortir

Le corps d'une erreur est lu par le client, et parfois affiché à l'utilisateur. Il ne doit **rien** contenir de l'intérieur du serveur :

- pas de trace de pile ;
- pas de requête SQL ni de message du pilote de base de données ;
- pas d'adresse IP, de nom de machine, de chemin de fichier ;
- pas de version de bibliothèque.

Ces informations aident un attaquant bien plus qu'un client. Dans la démonstration, la base indisponible a pour cause `dial tcp 10.0.3.7:5432: connection refused` : cette cause part au journal du serveur, et le client ne reçoit que « Service momentanément indisponible » et un délai.

```text
=== 6. Erreur technique passagère : la base ne répond pas
GET /commandes/c-base → 503 Service Unavailable
Content-Type: application/problem+json
Retry-After: 5
{
  "type": "https://api.boutique.example/problemes/indisponible",
  "title": "Service momentanément indisponible",
  "status": 503,
  "instance": "/commandes/c-base",
  "correlationId": "req-06"
}
```

Le lien entre les deux est l'**identifiant de corrélation** : le client le cite au support, l'équipe le retrouve dans le journal ([page suivante](../metier-technique/)).

## Le texte et la langue

Le `type` ne change jamais ; le `title` et le `detail` peuvent être traduits selon l'en-tête `Accept-Language` du client. Un client ne doit jamais tester le contenu de `detail` (`if strings.Contains(detail, "stock")`) : il change avec la langue et avec la formulation. Tout ce qu'un programme doit savoir passe par `type`, `status` et les membres d'extension.

## Côté client

```go
if resp.StatusCode >= 400 && resp.Header.Get("Content-Type") == "application/problem+json" {
	var p Probleme
	if err := json.NewDecoder(resp.Body).Decode(&p); err == nil {
		switch p.Type {
		case "https://api.boutique.example/problemes/rupture-de-stock":
			// proposer une quantité plus faible
		case "https://api.boutique.example/problemes/version-perimee":
			// recharger la fiche, puis réappliquer la modification
		}
	}
}
```

Le client tolérant du [chapitre II.4](../../evolution-api/compatibilite/) s'applique aussi : un `type` inconnu se traite selon la famille du code (`4xx` ou `5xx`), sans planter.
