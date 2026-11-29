---
title: "III.8.1 Les pannes partielles"
weight: 1
---

# III.8.1 Les pannes partielles

## Un service lent est pire qu'un service arrêté

Un service arrêté refuse la connexion tout de suite : l'appelant le sait en une milliseconde, et peut réagir. Un service **lent** accepte la connexion et ne répond pas. Pendant ce temps, l'appelant garde une connexion, une goroutine, de la mémoire, parfois une transaction ouverte et ses verrous ([chapitre I.4](../../../donnees/verrouillage/)). Si les requêtes arrivent plus vite qu'elles ne repartent, les ressources s'épuisent, et c'est **l'appelant** qui tombe à son tour. La panne remonte la chaîne, service après service : c'est la **panne en cascade**.

La loi de Little le dit simplement : le nombre de requêtes en cours est le débit multiplié par la durée. À 200 commandes par seconde, un paiement qui passe de 50 ms à 5 s fait passer la boutique de 10 requêtes en cours à 1 000.

## Le délai d'attente

Le premier remède est aussi le plus simple : **ne jamais attendre sans limite**. Le client HTTP par défaut de Go n'a aucun délai d'attente. En Go, le délai voyage avec le contexte :

```go
ctx, annuler := context.WithTimeout(ctx, 100*time.Millisecond)
defer annuler()
req, _ := http.NewRequestWithContext(ctx, "POST", urlPaiement, nil)
rep, err := http.DefaultClient.Do(req) // err après 100 ms : context deadline exceeded
```

La démonstration envoie vingt commandes simultanées à un paiement qui met une seconde à répondre :

```text
=== 1. Un service de paiement qui répond en 1 s
sans délai d'attente      : 20 commandes, durée moyenne environ 1.0 s, 0 abandonnées
délai d'attente de 100 ms : 20 commandes, durée moyenne environ 0.1 s, 20 abandonnées
```

Le délai ne rend pas le paiement plus rapide : il **borne le coût** de sa lenteur. La boutique libère ses ressources au bout de 100 ms, peut répondre « paiement indisponible, réessayez » ([chapitre II.5](../../../echanges/erreurs-api/)), et reste debout pour les autres clients.

## Choisir le délai

- **D'après les mesures** : un peu au-dessus du 99ᵉ centile de la durée normale de l'appel ([chapitre III.7](../../observer/) pour la mesurer). Trop court, il coupe des appels sains ; trop long, il ne protège plus.
- **Un budget pour toute la requête** : si l'utilisateur n'attendra pas plus de 2 s, la boutique ne peut pas accorder 2 s à chacun de ses trois appels. Le contexte Go porte une **échéance** : chaque appel en aval hérite de ce qui reste, et un service qui reçoit une requête déjà expirée ne la traite pas.
- **Arrêter le travail inutile** : côté serveur, `r.Context()` est annulé quand l'appelant abandonne. Le service lent de la démonstration le surveille, et cesse de travailler pour personne :

```go
select {
case <-time.After(time.Second): // le travail
case <-r.Context().Done():      // l'appelant a abandonné : inutile de continuer
}
```

Entre services HTTP, l'échéance ne traverse pas le réseau d'elle-même ; gRPC la transmet nativement (en-tête `grpc-timeout`), et avec HTTP on peut la passer dans un en-tête convenu.

Un délai d'attente transforme une lenteur en **échec rapide**. Reste à décider quoi faire de cet échec : réessayer, ou pas. C'est la [page suivante](../reessayer/).
