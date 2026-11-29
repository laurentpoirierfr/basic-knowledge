---
title: "II.3.2 Commande ou événement"
weight: 2
---

# II.3.2 Commande ou événement

En asynchrone, la boutique envoie un message et n'attend pas de réponse. Mais il y a deux sortes de messages, qui ne disent pas la même chose et ne créent pas les mêmes dépendances.

![Une commande est envoyée à un destinataire connu qui doit l'exécuter ; un événement est publié sans connaître ses abonnés](commande-evenement.svg)

## La commande : une intention adressée à quelqu'un

`PreparerColis` est une **commande** : un ordre, à l'impératif, adressé à un destinataire précis, l'entrepôt.

- **L'émetteur connaît le destinataire** et sait ce qu'il attend de lui.
- **Le destinataire peut refuser** : article introuvable, adresse invalide. L'émetteur doit donc prévoir une réponse, même tardive : un autre message, `ColisPrepare` ou `PreparationRefusee`.
- **La dépendance va de l'émetteur vers le destinataire** : la boutique connaît le format attendu par l'entrepôt. Si l'entrepôt change sa commande, la boutique doit suivre.

Une commande asynchrone découple dans le temps (la boutique n'attend pas), mais pas dans la conception : la boutique sait toujours qui fait quoi.

## L'événement : un fait annoncé à qui veut l'entendre

`CommandePayee` est un **événement** : un fait, au passé, publié sans destinataire.

- **L'émetteur ne connaît pas ses abonnés.** La boutique annonce que la commande est payée ; l'entrepôt, le service d'e-mails et la comptabilité s'y abonnent, chacun pour ses raisons.
- **Un fait ne se refuse pas.** La commande est payée, c'est acquis. Un abonné qui ne peut pas réagir (l'entrepôt n'a plus l'article) publie à son tour un événement, `RuptureConstatee`, que d'autres traiteront.
- **La dépendance s'inverse** : ce sont les abonnés qui dépendent du format de l'événement. Ajouter un programme de fidélité qui crédite des points à chaque achat ne demande aucune modification de la boutique.

C'est le découplage le plus fort : ni dans le temps, ni dans la conception, la boutique ne dépend des services qui réagissent à ses événements.

## Nommer les messages

Le nom dit la nature du message, et évite les malentendus :

| | Commande | Événement |
|---|---|---|
| Forme | verbe à l'impératif | participe passé |
| Exemples | `PreparerColis`, `EnvoyerConfirmation`, `RembourserPaiement` | `CommandePayee`, `ColisExpedie`, `PaiementRembourse` |
| Destinataires | un seul, connu | zéro, un ou plusieurs, inconnus de l'émetteur |
| Peut être refusé | oui | non : c'est un fait |
| Qui dépend de qui | l'émetteur du destinataire | les abonnés de l'émetteur |

Un message nommé comme un événement mais traité comme une commande (« `CommandePayee`, et l'entrepôt doit absolument répondre ») est un signe que le découpage est à revoir.

## Ce que contient un événement

Deux écoles s'opposent, et un même système mélange souvent les deux :

- **l'événement léger** ne contient que l'essentiel : `{"commande": "c42"}`. L'abonné rappelle la boutique pour obtenir le détail. Simple, mais il recrée un appel synchrone, et un couplage.
- **l'événement complet** contient ce dont les abonnés ont besoin : les lignes, l'adresse, les montants. L'abonné est autonome, mais le format de l'événement devient un contrat à faire évoluer avec soin (chapitre à venir sur l'évolution des API).

Dans tous les cas, l'événement porte un **identifiant unique**, qui sert aux abonnés à dédupliquer ([chapitre II.1](../../idempotence/cle/)), et la **date** à laquelle le fait s'est produit.

## Publier sans perdre

Publier un événement après avoir enregistré la commande est une double écriture : l'une peut réussir et l'autre échouer. Le [chapitre II.2](../../outbox/) montre comment le pattern outbox écrit l'événement dans la même transaction que la commande, et le publie ensuite sans risque de le perdre. C'est ce que suppose la simulation de ce chapitre.

La [page suivante](../choisir/) dit quand choisir l'appel synchrone, la commande ou l'événement.
