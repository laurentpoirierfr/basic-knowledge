---
title: "II.6 Files de messages en pratique"
bookCollapseSection: true
weight: 6
---

# Chapitre II.6 — Files de messages en pratique

Les chapitres II.2 et II.3 ont montré **pourquoi** publier des événements : l'outbox pour ne pas les perdre ([chapitre II.2](../outbox/)), l'asynchrone pour découpler les services ([chapitre II.3](../sync-async/)). Ce chapitre ouvre le courtier lui-même : comment il range les messages, ce qu'il garantit sur leur ordre, ce qui se passe quand un consommateur tombe, et que faire d'un message qui ne passe pas.

## Le fil rouge : les événements des commandes

La boutique publie un événement à chaque étape d'une commande (`CREEE`, `PAYEE`, `EXPEDIEE`), des paiements, des expéditions. Le courtier est **Redpanda**, compatible avec le protocole de Kafka : tout ce chapitre vaut aussi pour Kafka. Les programmes Go utilisent **franz-go** pour montrer les mécanismes du journal, et **Watermill** pour écrire les consommateurs comme dans une application.

| Ce que montre la démonstration | Résultat |
|---|---|
| 12 événements de 4 commandes, sur 3 partitions | l'ordre est gardé par commande ; trois commandes dans la même partition, une partition vide |
| 1 à 4 consommateurs dans un groupe | les partitions se répartissent ; le 4e consommateur ne reçoit rien |
| Un consommateur tombe avant de valider sa position | 4 messages relus : 14 débits naïfs, 10 avec déduplication |
| Un message illisible | sans file des messages morts, la partition est bloquée ; avec, 5 expédiés et 1 mis de côté |
| Un nouveau service | relit tout l'historique du topic |

## Plan du chapitre

1. [Le journal partitionné](journal/) : topics, partitions, positions, clé et ordre, groupes de consommateurs.
2. [Consommer sans perdre ni doubler](consommer/) : valider sa position après le traitement, et dédupliquer.
3. [Les messages qui échouent](echecs/) : le message empoisonné, la file des messages morts, la relecture.
