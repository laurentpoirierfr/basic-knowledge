---
title: "II.6.1 Le journal partitionné"
weight: 1
---

# II.6.1 Le journal partitionné

## Un journal, pas une file

Une file classique (RabbitMQ, une file de base de données) **retire** le message une fois consommé. Kafka, Redpanda et NATS JetStream gardent un **journal** : les messages sont ajoutés à la fin, numérotés, et **restent** jusqu'à l'expiration de leur durée de rétention (sept jours, un an, ou toujours). Chaque consommateur retient seulement sa **position** (*offset*) : le numéro du prochain message à lire. Deux services peuvent lire le même journal à leur rythme, et un troisième peut arriver plus tard et tout relire ([page II.6.3](../echecs/)).

## Topics et partitions

Un **topic** regroupe les messages d'un même sujet : `commandes`, `paiements`, `expeditions`. Pour passer à l'échelle, il est découpé en **partitions** : des journaux indépendants, chacun avec ses propres positions, répartis entre les serveurs du courtier.

![Le topic commandes et ses trois partitions : le producteur range chaque événement selon la clé de commande ; deux consommateurs du groupe facturation se partagent les partitions](journal.svg)

## La clé choisit la partition

Le producteur donne à chaque message une **clé** ; un hachage de la clé choisit la partition. Tous les messages d'une même clé vont donc dans la même partition, **dans l'ordre où ils ont été produits**. La démonstration publie trois événements pour chacune de quatre commandes, en les entrecroisant :

```text
=== 1. La clé choisit la partition : topic commandes, 3 partitions
12 événements produits, dans l'ordre : c1 CREEE, c2 CREEE, c3 CREEE, c4 CREEE, c1 PAYEE, …
partition 0 : 
partition 1 : c2 CREEE, c2 PAYEE, c2 EXPEDIEE
partition 2 : c1 CREEE, c3 CREEE, c4 CREEE, c1 PAYEE, c3 PAYEE, c4 PAYEE, c1 EXPEDIEE, c3 EXPEDIEE, c4 EXPEDIEE
```

Trois leçons :

- **L'ordre est garanti par clé, et seulement par clé.** Chaque commande voit `CREEE`, puis `PAYEE`, puis `EXPEDIEE`. Entre `c1` et `c2`, aucun ordre n'existe : elles sont dans deux partitions lues indépendamment.
- **Le choix de la clé est un choix métier.** Une clé par commande ordonne les événements d'une commande ; une clé par client ordonnerait toutes les commandes d'un client. Sans clé, les messages sont répartis au hasard, et aucun ordre ne tient.
- **Le hachage ne répartit pas toujours bien.** Ici, trois commandes sur quatre tombent dans la même partition, et la partition 0 ne reçoit rien. Avec des milliers de clés, la répartition s'équilibre ; avec quelques clés très actives (un gros client), une partition peut être surchargée.

## Le groupe de consommateurs

Un service qui consomme un topic forme un **groupe de consommateurs**. Le courtier répartit les partitions entre les membres du groupe : **chaque partition est lue par un seul membre à la fois**, ce qui préserve l'ordre par clé. Quand un membre arrive ou part, le courtier refait la répartition (*rééquilibrage*).

```text
=== 2. Un groupe de consommateurs se partage les partitions
1 consommateur(s) dans le groupe facturation : partitions par consommateur : A 3
2 consommateur(s) dans le groupe facturation : partitions par consommateur : A 2, B 1
3 consommateur(s) dans le groupe facturation : partitions par consommateur : A 1, B 1, C 1
4 consommateur(s) dans le groupe facturation : partitions par consommateur : A 1, B 1, C 1, D 0
```

Le **nombre de partitions borne le parallélisme** : avec 3 partitions, un 4e consommateur attend sans rien faire. On choisit donc le nombre de partitions d'après le parallélisme visé, avec une marge, car l'augmenter plus tard change la partition de certaines clés, et casse l'ordre pendant la transition.

Deux groupes différents (la facturation, les statistiques) lisent chacun **tous** les messages, chacun avec ses propres positions : c'est la diffusion du [chapitre II.3](../../sync-async/commande-evenement/), un abonné par groupe.

La [page suivante](../consommer/) montre ce qui se passe quand un consommateur tombe au milieu de sa lecture.
