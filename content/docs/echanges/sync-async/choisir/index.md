---
title: "II.3.3 Que choisir"
weight: 3
---

# II.3.3 Que choisir

L'asynchrone n'est pas meilleur que le synchrone : il déplace la difficulté. Le client obtient sa réponse plus vite et le paiement ne dépend plus de l'entrepôt, mais la confirmation n'est plus immédiate, et l'état du système est un moment incohérent : la commande est payée, le colis n'est pas encore en préparation. La question est donc, pour chaque interaction : **qui a besoin de la réponse, et quand ?**

## La règle

- **Synchrone, quand l'appelant a besoin de la réponse pour continuer.** Le paiement : sans réponse de la banque, la boutique ne sait pas si elle doit confirmer la commande. Une lecture : la page produit a besoin du prix pour s'afficher.
- **Asynchrone, quand l'appelant n'a pas besoin de la réponse**, ou peut l'obtenir plus tard. L'e-mail de confirmation, la préparation du colis, la mise à jour de la comptabilité, le calcul des points de fidélité.
- **Un événement plutôt qu'une commande**, quand l'émetteur n'a pas à savoir qui réagit. Une commande quand un destinataire précis doit faire une chose précise et en rendre compte.

| Interaction | Choix | Pourquoi |
|---|---|---|
| Débiter la carte | synchrone | la boutique ne peut pas confirmer sans le résultat |
| Afficher le stock d'un produit | synchrone (lecture) | l'écran en a besoin maintenant |
| Réserver le stock au paiement | synchrone, ou dans la même base | une vente sans stock coûte plus cher qu'une attente ; la simulation le traite en asynchrone, pour simplifier |
| Préparer le colis | événement `CommandePayee` | l'entrepôt peut le faire dans la minute, ou après une panne |
| Envoyer la confirmation | événement `CommandePayee` | quelques secondes de retard ne gênent personne |
| Rembourser une commande annulée | commande `RembourserPaiement` | un destinataire précis, qui doit rendre compte |

## Entre les deux : « 202 Accepted »

Quand une opération est longue (générer une facture en PDF, exporter un catalogue, préparer un remboursement), la réponse synchrone devient une **promesse**. L'API répond tout de suite `202 Accepted`, avec l'adresse où suivre le traitement :

```http
POST /exports HTTP/1.1

HTTP/1.1 202 Accepted
Location: /exports/0193b7d2
```

```http
GET /exports/0193b7d2 HTTP/1.1

HTTP/1.1 200 OK
{"statut": "en_cours", "progression": 0.4}
```

Le client interroge l'adresse, ou reçoit une notification à la fin. Le travail lui-même passe par une file de tâches ou un message ([annexe A](../../../annexes/postgresql/polyvalence/)). La requête initiale doit être idempotente, avec une clé d'idempotence ([chapitre II.1](../../idempotence/cle/)) : sinon, un double clic lance deux exports.

## Ce que l'asynchrone impose

- **Montrer l'état intermédiaire à l'utilisateur.** « Votre commande est confirmée, vous recevrez un e-mail sous quelques minutes », plutôt que de laisser croire que tout est fait. L'écran de suivi affiche « paiement accepté », puis « en préparation ».
- **Accepter la cohérence à terme.** Pendant quelques secondes, ou quelques minutes après une panne, la comptabilité ne voit pas encore la vente. C'est l'objet du [chapitre III.1](../../../architecture/coherence/).
- **Rendre les consommateurs idempotents**, puisque la livraison est « au moins une fois » ([chapitre II.2](../../outbox/consommateur/)).
- **Surveiller les retards**, pas seulement les erreurs : la longueur des files, l'âge du plus vieux message non traité. Dans la simulation, une panne de dix minutes de l'entrepôt laisse 1 827 colis en attente, préparés jusqu'à 10 min 30 s plus tard : c'est acceptable, à condition de le savoir.
- **Tracer un parcours de bout en bout** : une commande traverse plusieurs services, à des moments différents. Un identifiant de corrélation, propagé dans chaque message, permet de reconstituer son histoire.

## La simulation

Le programme [`exemples/sync-async`](https://github.com/laurentpoirierfr/basic-knowledge/tree/main/exemples/sync-async) simule 10 000 paiements sur une heure. Le temps est simulé et le tirage aléatoire a une graine fixe : les résultats sont identiques à chaque exécution, sans aucune attente. Les latences et disponibilités des services sont des hypothèses plausibles, pas des mesures : ce sont les écarts entre les deux modes qui comptent.

```text
10000 paiements sur une heure ; services : paiement 120 ms (99,9 %), stock 30 ms (99,9 %),
entrepôt 80 ms (99,5 %), e-mails 200 ms (99 %) ; 1 % des appels 5 fois plus lents.
```

## Ce qu'il faut retenir du chapitre

- **Un appel synchrone couple dans le temps** : les disponibilités se multiplient, les latences s'additionnent, une lenteur se propage jusqu'à la panne en cascade.
- **Un message asynchrone découple dans le temps** ; un **événement** découple aussi dans la conception, puisque l'émetteur ne connaît pas ses abonnés.
- **Une commande est une intention adressée à quelqu'un, un événement est un fait annoncé à qui veut l'entendre** : le nom le dit, à l'impératif ou au passé.
- **Synchrone quand l'appelant a besoin de la réponse pour continuer, asynchrone sinon**, et `202 Accepted` pour les traitements longs.
- **L'asynchrone se paie en cohérence à terme** : afficher l'état intermédiaire, rendre les consommateurs idempotents, surveiller les retards.
