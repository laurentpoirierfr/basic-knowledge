---
title: "III.8.3 Protéger un service"
weight: 3
---

# III.8.3 Protéger un service

Les remèdes de la page précédente sont ceux de l'**appelant**. Un service doit aussi se protéger lui-même : de clients trop gourmands, d'une dépendance qui accapare ses ressources, d'une charge qui dépasse ce qu'il peut servir.

## Limiter le débit

Un client mal écrit, un script de test lancé en production, ou un robot, envoie trois fois plus de requêtes que prévu. Sans limite, il consomme la capacité de tous les autres. L'algorithme le plus courant est le **seau à jetons** :

![Le seau à jetons : 100 jetons ajoutés par seconde, 10 au plus dans le seau ; une requête prend un jeton, ou reçoit un refus 429 si le seau est vide](seau.svg)

En Go, le paquet `golang.org/x/time/rate` l'implémente :

```go
limite := rate.NewLimiter(100, 10) // 100 par seconde, rafale de 10
if !limite.Allow() {
	w.Header().Set("Retry-After", "1")
	w.WriteHeader(http.StatusTooManyRequests)
	return
}
```

```text
=== 5. Limitation de débit : seau à jetons de 100 par seconde, rafale de 10
300 requêtes en 1 s : 109 acceptées, 191 refusées par 429 Too Many Requests
premier refus : la requête n° 15 (la rafale de 10, plus les jetons regagnés pendant ce temps)
```

La limite s'applique **par client** (par clé d'API, par utilisateur du jeton, [chapitre III.6](../../authentification/)) et non globalement : sinon, un seul client gourmand prive tous les autres. Le `429` avec `Retry-After` dit au client quand revenir ; un client bien écrit le respecte, et c'est une erreur temporaire qu'il peut réessayer ([page III.8.2](../reessayer/)). Avec plusieurs instances du service, la limite se partage, par exemple dans Redis, ou s'applique en amont, dans la passerelle d'API.

## Cloisonner

Un navire est divisé en compartiments étanches : une voie d'eau n'en inonde qu'un. Une **cloison** (*bulkhead*) fait de même dans un service : chaque dépendance reçoit son propre lot de ressources (connexions, goroutines, places dans un sémaphore). Si la boutique peut servir 100 requêtes à la fois, et que le catalogue devient lent, les appels au catalogue ne doivent pas occuper les 100 places : on leur en réserve 30, et les commandes, qui n'ont pas besoin du catalogue, continuent de passer.

En Go, un canal tamponné suffit comme sémaphore :

```go
// Non compilé : une cloison de 30 places pour les appels au catalogue.
var placesCatalogue = make(chan struct{}, 30)

select {
case placesCatalogue <- struct{}{}:
	defer func() { <-placesCatalogue }()
	// appeler le catalogue
default:
	// cloison pleine : refuser tout de suite, ou servir une réponse de repli
}
```

Le pool de connexions PostgreSQL est déjà une cloison : `pgxpool` limite le nombre de connexions ouvertes, et une requête qui attend une connexion attend dans son propre délai.

## Délester

Quand la charge dépasse la capacité, mieux vaut refuser vite une partie des requêtes que les servir toutes trop lentement. Le **délestage** (*load shedding*) refuse les requêtes en trop, par `503` avec `Retry-After`, dès l'entrée. On peut délester par ordre d'importance : les sondes et le paiement passent, les recommandations et les statistiques attendent.

## Se dégrader avec mesure

Quand une dépendance est indisponible (délai dépassé, coupe-circuit ouvert, cloison pleine), le service peut souvent répondre quand même, en moins bien :

- la fiche produit sans les recommandations ;
- le catalogue depuis le cache, même un peu périmé ([chapitre III.5](../../cache/)) ;
- la commande acceptée, et le paiement traité plus tard par un message ([chapitre II.3](../../../echanges/sync-async/)).

La **réponse de repli** se décide avec le métier, comme une compensation ([chapitre III.2](../../saga/)) : afficher un prix périmé est acceptable sur une fiche, pas au moment de payer.

## Tester la résilience

Un remède jamais exercé ne marche pas le jour où l'on en a besoin. On **injecte des pannes** : un service ralenti, une dépendance coupée, une perte de paquets, en recette puis, prudemment, en production. C'est l'ingénierie du chaos ; la démonstration de ce chapitre en est une version minuscule, et ses scénarios se transforment sans peine en tests automatiques.

## La démonstration

Le script [`exemples/resilience/demo.sh`](https://github.com/laurentpoirierfr/basic-knowledge/tree/main/exemples/resilience) n'a besoin que de Go : les services sont des serveurs HTTP locaux, et le coupe-circuit et la limitation de débit avancent une horloge simulée. Les pannes sont tirées avec une graine fixe : deux exécutions successives ont donné une sortie identique. Sortie complète : [`resultats.txt`](https://github.com/laurentpoirierfr/basic-knowledge/blob/main/exemples/resilience/resultats.txt).

## Ce qu'il faut retenir du chapitre

- **Un service lent est pire qu'un service arrêté** : il épuise les ressources de ses appelants. Tout appel réseau a un **délai d'attente**, pris dans le budget de la requête.
- **Réessayer seulement ce qui est temporaire et idempotent**, avec une attente exponentielle et de la gigue, et à un seul étage, pour éviter la tempête.
- **Le coupe-circuit** transforme une panne en échec immédiat, et laisse le service redémarrer.
- **Un service se protège** : limite de débit par client (`429`), cloisons par dépendance, délestage (`503`).
- **Se dégrader plutôt que tomber**, avec des réponses de repli décidées avec le métier ; et **injecter des pannes** pour vérifier que tout cela fonctionne.
