---
title: "II.1.3 Rejouer sans aggraver"
weight: 3
aliases:
  - /docs/idempotence/rejeu/
---

# II.1.3 Rejouer sans aggraver

Une opération idempotente peut être rejouée sans danger pour les données. Reste à rejouer sans danger pour le système : des rejeux mal réglés transforment une panne passagère en panne durable.

## Quoi rejouer

Toutes les erreurs ne méritent pas un rejeu. La règle : **on rejoue ce qui peut réussir à l'identique plus tard**, jamais ce qui échouera de nouveau.

| Réponse | Rejouer ? | Raison |
|---|---|---|
| Coupure réseau, délai dépassé | oui, si l'opération est idempotente | On ne sait pas si elle a eu lieu. |
| `502`, `503`, `504` | oui | Le service est momentanément indisponible. |
| `429 Too Many Requests` | oui, après le délai de `Retry-After` | Le service demande de ralentir. |
| `409 Conflict` sur une clé `en_cours` | oui | La première requête n'a pas fini. |
| SQLSTATE `40001`, `40P01` | oui, toute la transaction | Erreur de sérialisation, interblocage ([chapitre I.3](../../../donnees/transactions/isolation/)). |
| `400`, `401`, `403`, `404`, `422` | **non** | La même requête échouera de la même façon. |
| `500` | avec prudence | Souvent un bogue, qui se reproduira. |

## À quel rythme

Rejouer aussitôt, en boucle, est la pire stratégie : un service qui peine à redémarrer reçoit tout à coup plusieurs fois sa charge normale. Quatre réglages évitent cela.

1. **Un délai croissant** (*exponential backoff*) : 100 ms, puis 200 ms, 400 ms, 800 ms… Chaque échec laisse plus de temps au service pour se rétablir.
2. **Un plafond** : le délai ne dépasse pas, par exemple, 10 secondes.
3. **Une limite** : un nombre maximal de tentatives, ou mieux, une échéance globale. Au-delà, on renonce et on remonte l'erreur.
4. **De la gigue** (*jitter*) : chaque délai est tiré au hasard entre 0 et sa valeur maximale.

La gigue est le réglage le plus souvent oublié. Sans elle, tous les clients touchés par la même panne rejouent aux mêmes instants :

![Trois clients rejouent après une panne : sans gigue, leurs rejeux tombent aux mêmes instants et forment des pics ; avec gigue, ils se dispersent dans le temps](gigue.svg)

En Go, un client qui rejoue un paiement avec une clé d'idempotence :

```go
func Payer(ctx context.Context, c *http.Client, url string, corps []byte) (*http.Response, error) {
	cle := uuid.Must(uuid.NewV7()).String() // une clé par intention, réutilisée à chaque essai

	ctx, annuler := context.WithTimeout(ctx, 30*time.Second) // échéance globale
	defer annuler()

	const base, plafond = 100 * time.Millisecond, 10 * time.Second
	for essai := 0; ; essai++ {
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(corps))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", cle)

		resp, err := c.Do(req)
		if err == nil && !rejouable(resp.StatusCode) {
			return resp, nil // succès, ou erreur définitive
		}
		if err == nil {
			resp.Body.Close()
		}

		attente := min(plafond, base<<min(essai, 20))         // délai croissant, plafonné
		attente = time.Duration(rand.Int64N(int64(attente)))  // gigue complète (math/rand/v2)
		select {
		case <-time.After(attente):
		case <-ctx.Done():
			return nil, fmt.Errorf("paiement abandonné après %d essais : %w", essai+1, ctx.Err())
		}
	}
}

func rejouable(code int) bool {
	return code == 409 || code == 429 || code == 502 || code == 503 || code == 504
}
```

La clé est créée une seule fois, avant la boucle. C'est elle qui rend la boucle sans danger : sans elle, chaque tentative pourrait débiter le client.

## Ne rejouer qu'à un seul niveau

Un navigateur appelle la boutique, qui appelle le service de paiement, qui appelle la banque. Si chaque niveau rejoue trois fois, une seule panne de la banque provoque 3 × 3 × 3 = 27 appels. Les rejeux se multiplient d'un niveau à l'autre, au pire moment.

- **On rejoue à un seul niveau**, en général le plus proche de l'utilisateur ou de l'appelant qui connaît l'intention.
- **Les niveaux intermédiaires échouent vite** et remontent l'erreur, au lieu de rejouer chacun de leur côté.
- **On fixe un budget** : par exemple, pas plus de 10 % de requêtes rejouées. Au-delà, le service appelé est en difficulté, et un *disjoncteur* (*circuit breaker*) cesse de l'appeler pendant un moment.

## Ce qu'il faut retenir du chapitre

- **Un appel sans réponse a peut-être eu lieu.** On ne peut pas le savoir : il faut pouvoir le rejouer.
- **Rejouer exige l'idempotence.** Un identifiant choisi par le client, ou une clé d'idempotence enregistrée dans la même transaction que l'effet.
- **Une clé par intention**, pas par tentative, et propagée aux services appelés.
- **Les messages se dédupliquent par leur identifiant**, dans la même transaction que leur effet.
- **On rejoue peu, à un seul niveau, avec un délai croissant, un plafond, une échéance et de la gigue.**
