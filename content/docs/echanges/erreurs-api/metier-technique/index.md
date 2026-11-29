---
title: "II.5.3 Erreur métier ou technique"
weight: 3
---

# II.5.3 Erreur métier ou technique

Toutes les erreurs ne se valent pas. Une **erreur métier** (rupture de stock, commande introuvable, saisie invalide) fait partie du fonctionnement normal : le client peut y réagir, et ce n'est pas un incident. Une **erreur technique** (base indisponible, délai dépassé, bogue) est un incident : le client n'y peut rien, l'équipe doit le savoir.

| | Erreur métier | Erreur technique |
|---|---|---|
| Exemples | rupture de stock, version périmée, saisie invalide | base indisponible, service en amont trop lent, panique |
| Code HTTP | `4xx` | `5xx` |
| Le client peut | corriger, proposer une alternative | réessayer plus tard |
| Journal | niveau information | niveau erreur, avec la cause complète |
| Alerte | non (sauf une hausse anormale) | oui |

## Modéliser les erreurs en Go

Le domaine nomme ses erreurs, sans rien savoir de HTTP :

```go
// Les erreurs métier sont des valeurs connues du domaine.
var (
	ErrCommandeIntrouvable = errors.New("commande introuvable")
	ErrRuptureDeStock      = errors.New("rupture de stock")
	ErrVersionPerimee      = errors.New("la commande a été modifiée depuis votre lecture")
)

// ErrValidation porte une erreur par champ de la requête.
type ErrValidation struct{ Champs map[string]string }

// ErrIndisponible est une erreur technique passagère : la base ne répond pas.
type ErrIndisponible struct {
	Cause        error
	ReessaiDansS int
}
```

Les couches intermédiaires ajoutent du contexte en **enveloppant** l'erreur avec `%w`, sans la perdre :

```go
return fmt.Errorf("réservation de %d × %s : %w", quantite, produitID, ErrRuptureDeStock)
```

`errors.Is` et `errors.As` retrouvent l'erreur d'origine à travers les enveloppes. Les noms suivent la convention `Err<Nom>` de l'[annexe B](../../../annexes/nommage/code-outillage/).

## Traduire en un seul endroit

![Le domaine renvoie une erreur nommée, une seule fonction la traduit en réponse problem+json pour le client, et le journal reçoit le détail complet](parcours.svg)

Les gestionnaires HTTP renvoient une `error`, comme n'importe quelle fonction Go. Un adaptateur l'intercepte, et **une seule** fonction la traduit :

```go
func traduire(err error, r *http.Request) (Probleme, http.Header) {
	h := http.Header{}
	p := Probleme{Instance: r.URL.Path}
	var validation ErrValidation
	var indispo ErrIndisponible
	switch {
	case errors.As(err, &validation):
		p.Type, p.Title, p.Status = baseTypes+"requete-invalide", "La requête est invalide", http.StatusUnprocessableEntity
		// … une erreur par champ
	case errors.Is(err, ErrCommandeIntrouvable):
		p.Type, p.Title, p.Status = baseTypes+"commande-introuvable", "Commande introuvable", http.StatusNotFound
	case errors.Is(err, ErrRuptureDeStock):
		p.Type, p.Title, p.Status = baseTypes+"rupture-de-stock", "Rupture de stock", http.StatusConflict
	case errors.Is(err, ErrVersionPerimee):
		p.Type, p.Title, p.Status = baseTypes+"version-perimee", "Version périmée", http.StatusPreconditionFailed
	case errors.As(err, &indispo):
		p.Type, p.Title, p.Status = baseTypes+"indisponible", "Service momentanément indisponible", http.StatusServiceUnavailable
		h.Set("Retry-After", fmt.Sprint(indispo.ReessaiDansS))
	default:
		// Erreur inattendue : rien d'interne ne sort, tout part au journal.
		p.Type, p.Title, p.Status = "about:blank", "Erreur interne", http.StatusInternalServerError
	}
	return p, h
}
```

- **Une erreur inconnue devient un `500` sans détail.** C'est le comportement par défaut, sûr : une erreur qu'on n'a pas prévue de montrer n'est jamais montrée.
- **Une panique aussi.** L'adaptateur la récupère (`recover`) et la traite comme une erreur inattendue, au lieu de couper la connexion.
- **Ajouter gRPC, ou un consommateur de messages, ne touche pas au domaine** : il suffit d'une seconde fonction de traduction.

## Journaliser avec un identifiant de corrélation

Chaque requête porte un identifiant de corrélation, reçu dans l'en-tête `Correlation-Id` ou créé à l'entrée. Il est renvoyé dans le problème, et écrit dans le journal :

```text
level=INFO msg="requête en erreur" statut=409 type=https://api.boutique.example/problemes/rupture-de-stock erreur="réservation de 5 × p3 : rupture de stock" correlation=req-04
level=ERROR msg="requête en erreur" statut=503 type=https://api.boutique.example/problemes/indisponible erreur="service indisponible : dial tcp 10.0.3.7:5432: connection refused" correlation=req-06
level=ERROR msg="requête en erreur" statut=500 type=about:blank erreur="panique : runtime error: index out of range [3] with length 0" correlation=req-07
```

- **Le niveau dépend de la nature** : `INFO` pour une erreur métier, `ERROR` pour une erreur technique. Les alertes se règlent sur `ERROR`, et ne sonnent pas à chaque rupture de stock.
- **Le journal garde tout** : l'erreur enveloppée complète, avec sa cause et son contexte, ce que la réponse ne montre jamais.
- **L'identifiant relie les deux** : le client qui signale un problème cite `req-07`, et l'équipe retrouve la ligne exacte. Dans un système réparti, cet identifiant voyage aussi dans les messages ([chapitre II.3](../../sync-async/choisir/)), et un traçage distribué (OpenTelemetry, en-tête `traceparent`) le généralise.

## En gRPC

gRPC a ses propres codes, et le même partage entre la faute du client et celle du serveur :

| Code gRPC | Équivalent HTTP | Dans la boutique | Rejouer ? |
|---|---|---|---|
| `INVALID_ARGUMENT` | `400`, `422` | quantité nulle | non |
| `UNAUTHENTICATED` | `401` | jeton expiré | après réauthentification |
| `PERMISSION_DENIED` | `403` | commande d'un autre client | non |
| `NOT_FOUND` | `404` | commande inconnue | non |
| `ALREADY_EXISTS` | `409` | doublon | non |
| `FAILED_PRECONDITION` | `400`, `409`, `412` | état incompatible : commande déjà expédiée | après correction de l'état |
| `ABORTED` | `409` | conflit de concurrence ([chapitre I.3](../../../donnees/transactions/isolation/)) | oui, toute l'opération |
| `RESOURCE_EXHAUSTED` | `429` | limite de débit | oui, plus tard |
| `UNAVAILABLE` | `503` | base indisponible | oui |
| `DEADLINE_EXCEEDED` | `504` | délai dépassé | si idempotent |
| `INTERNAL` | `500` | bogue | prudemment |

Les détails d'une erreur gRPC passent par des messages standard (`google.rpc.ErrorInfo` pour le type et le domaine, `google.rpc.BadRequest` pour les erreurs par champ), l'équivalent du `type` et des `erreurs` de `problem+json`.

## La démonstration

Le programme [`exemples/erreurs-api`](https://github.com/laurentpoirierfr/basic-knowledge/tree/main/exemples/erreurs-api) démarre l'API, l'interroge sur les sept cas, puis affiche le journal du serveur : `go run .`, sans conteneur. Sortie complète : [`resultats.txt`](https://github.com/laurentpoirierfr/basic-knowledge/blob/main/exemples/erreurs-api/resultats.txt).

## Ce qu'il faut retenir du chapitre

- **Le code HTTP dit à qui revient la faute** : `4xx` la requête, `5xx` le serveur. Jamais d'erreur sous un `200`, jamais de `500` pour une saisie invalide.
- **`application/problem+json` (RFC 9457)** : un `type` stable pour les programmes, un `title` et un `detail` pour les humains, une erreur par champ avec un pointeur JSON.
- **Rien d'interne ne sort** : ni trace, ni SQL, ni adresse. Le détail part au journal.
- **Le domaine nomme ses erreurs, une seule fonction les traduit**, et toute erreur imprévue devient un `500` muet.
- **Un identifiant de corrélation relie la réponse au journal**, et le niveau du journal distingue l'erreur métier de l'incident.
