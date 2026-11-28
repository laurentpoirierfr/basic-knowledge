---
title: "II.2 Le pattern outbox"
bookCollapseSection: true
weight: 6
aliases:
  - /docs/outbox/
---

# Chapitre II.2 — Le pattern outbox

Une commande payée ne concerne pas que la boutique. Le service des e-mails doit envoyer la confirmation, l'entrepôt doit préparer le colis, la comptabilité doit émettre la facture. La boutique les prévient en publiant un événement, `CommandePayee`, sur un courtier de messages (NATS, Kafka, RabbitMQ).

Il faut donc écrire à deux endroits : dans la base, et sur le courtier. Aucune transaction ne couvre les deux. Ce chapitre montre pourquoi cette **double écriture** perd des événements, et comment le pattern **outbox** la remplace par une seule écriture, dans la base, suivie d'une publication rejouable.

## Le fil rouge : prévenir les autres services

Le [chapitre II.1](../idempotence/) s'arrêtait au paiement validé. On suit maintenant l'événement qui en découle, de la transaction jusqu'au service qui envoie l'e-mail de confirmation.

Une démonstration en Go accompagne le chapitre. Elle passe 1 000 commandes avec un courtier simulé qui échoue parfois, et un processus qui tombe en panne au mauvais moment :

| Mode | Messages reçus | Doublons | E-mails envoyés | Événements perdus |
|---|---|---|---|---|
| Double écriture | 955 | 0 | 955 | ❌ 45 |
| Outbox | 1 380 | 380 | 1 000 | ✅ 0 |

## Plan du chapitre

1. [La double écriture](double-ecriture/) : pourquoi écrire en base puis publier, ou l'inverse, finit toujours par diverger.
2. [La table outbox et son relais](table-relais/) : écrire l'événement dans la transaction, puis le publier ; ordre, réveil, purge.
3. [Côté consommateur](consommateur/) : livraison au moins une fois, déduplication, et la capture des changements (CDC) comme alternative au relais.
