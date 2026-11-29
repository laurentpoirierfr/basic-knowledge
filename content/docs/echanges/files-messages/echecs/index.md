---
title: "II.6.3 Les messages qui échouent"
weight: 3
---

# II.6.3 Les messages qui échouent

## Le message empoisonné

Un producteur bogué publie une expédition au JSON invalide. Le consommateur échoue, ne valide pas sa position, relit le message, échoue encore. Comme une partition se lit dans l'ordre, **tous les messages suivants attendent** derrière lui. C'est le **message empoisonné** (*poison pill*) : un seul message bloque une partition entière, et l'alerte arrive quand le retard se voit ([chapitre III.7](../../../architecture/observer/)).

Les consommateurs de cette page sont écrits avec **[Watermill](https://github.com/ThreeDotsLabs/watermill)**, une bibliothèque Go qui fait pour les messages ce que `net/http` fait pour les requêtes : un **routeur** reçoit les messages d'un abonné (ici l'adaptateur Kafka, qui fonctionne avec Redpanda), appelle un **gestionnaire**, et applique des **middlewares** autour de lui. Le gestionnaire ne connaît ni Kafka ni les positions :

```go
func (c *compteurs) gestionnaire(msg *message.Message) error {
	var e expedition
	if err := json.Unmarshal(msg.Payload, &e); err != nil {
		return fmt.Errorf("message illisible : %w", err)
	}
	// … expédier e.Commande
	return nil
}
```

Une erreur renvoyée par le gestionnaire **rejette** le message (*nack*) : le routeur ne valide pas sa position, et le message est relivré. Avec le seul middleware `Retry` :

```text
=== 4. Un message empoisonné (Watermill : routeur, Retry, PoisonQueue)
6 expéditions publiées ; la 3e est illisible : {"commande": c3
Retry seul         : 2 expédiés, c3 essayé plus de 30 fois, c4 à c6 bloqués derrière lui
```

Réessayer est utile pour une panne passagère ([chapitre III.8](../../../architecture/resilience/reessayer/)), inutile pour un message illisible : il le restera.

## La file des messages morts

Le remède est de **mettre de côté** le message après quelques essais, dans une file à part, la **file des messages morts** (*dead letter queue*), et de continuer. Watermill l'offre avec le middleware `PoisonQueue`, placé **autour** de `Retry` :

```go
poison, err := middleware.PoisonQueue(pub, "expeditions.morts")
routeur.AddMiddleware(
	poison, // le plus extérieur : reçoit l'échec une fois les essais épuisés
	middleware.Retry{MaxRetries: 2, InitialInterval: time.Millisecond}.Middleware,
)
routeur.AddConsumerHandler("expedier", "expeditions", abonne("expedition"), c.gestionnaire)
```

![Un routeur Watermill : Retry réessaie trois fois le gestionnaire, puis PoisonQueue envoie le message illisible dans expeditions.morts ; les cinq autres sont expédiés](poison.svg)

```text
PoisonQueue, Retry : 5 expédiés ([c1 c2 c4 c5 c6]), c3 essayé 3 fois puis mis de côté
dans expeditions.morts : {"commande": c3
  reason_poisoned  : message illisible : invalid character 'c' looking for beginning of value
  topic_poisoned   : expeditions
  handler_poisoned : expedier
```

Le message mort garde son contenu d'origine, et Watermill y ajoute en métadonnées la raison de l'échec, le topic et le gestionnaire. La partition avance, les cinq autres expéditions partent.

Une file des messages morts n'est utile que si quelqu'un la regarde :

- **une alerte** dès qu'elle reçoit un message ;
- **un outil pour rejouer** : une fois le producteur corrigé, ou le message réparé à la main, on le republie dans le topic d'origine ;
- **distinguer les erreurs** : un message illisible part tout de suite chez les morts ; une base indisponible se réessaie, et ne doit pas remplir la file des morts pendant une panne.

## L'ordre, encore

Mettre un message de côté, c'est **traiter les suivants avant lui**. Si c3 est un `PAYEE` et que le suivant pour la même commande est un `EXPEDIEE`, l'entrepôt expédie une commande dont il n'a pas vu le paiement. Quand l'ordre par clé compte, deux choix :

- mettre de côté aussi les messages suivants **de la même clé**, jusqu'à ce que le premier soit réglé ;
- rendre le consommateur tolérant au désordre : il vérifie l'état de la commande ([chapitre III.1](../../../architecture/coherence/)) ou ignore un événement plus ancien que ce qu'il connaît déjà, grâce à une version ([chapitre I.4](../../../donnees/verrouillage/optimiste/)).

## Relire l'historique

Parce que le journal garde les messages, un service qui arrive plus tard peut **tout relire** depuis le début de la rétention :

```text
=== 5. Relire l'historique
un nouveau groupe, statistiques, démarre au début du topic commandes : 12 événements relus, 4 commandes payées
```

C'est ainsi qu'on construit un nouveau service, ou qu'on reconstruit une projection après un bogue : on remet la position du groupe au début, et on rejoue. Cela suppose des consommateurs idempotents ([page précédente](../consommer/)), et un format d'événement qui évolue sans casser les anciens messages ([chapitre II.4](../../evolution-api/)), qu'on vérifie par des tests de contrat ([chapitre III.9](../../../architecture/tests/contrats/)).

## La démonstration

Le script [`exemples/files-messages/demo.sh`](https://github.com/laurentpoirierfr/basic-knowledge/tree/main/exemples/files-messages) démarre un Redpanda v25.2.4 en mode développement, puis lance le programme Go : franz-go pour les sections 1, 2, 3 et 5, Watermill pour la section 4. Deux exécutions successives ont donné une sortie identique. Sortie complète : [`resultats.txt`](https://github.com/laurentpoirierfr/basic-knowledge/blob/main/exemples/files-messages/resultats.txt).

## Ce qu'il faut retenir du chapitre

- **Un journal, pas une file** : les messages restent ; chaque groupe de consommateurs retient sa position, et peut relire.
- **La clé choisit la partition, et l'ordre ne vaut que par clé** : choisir la clé selon l'ordre dont le métier a besoin.
- **Le nombre de partitions borne le parallélisme** d'un groupe de consommateurs.
- **Valider sa position après le traitement** : rien n'est perdu, mais des messages sont relus. Le consommateur déduplique par l'identifiant de l'événement, dans la même transaction que l'effet.
- **Un message empoisonné bloque une partition** : quelques essais, puis la file des messages morts, surveillée et rejouable. Avec Watermill, `PoisonQueue` autour de `Retry`.
