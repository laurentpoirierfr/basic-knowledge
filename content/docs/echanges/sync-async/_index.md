---
title: "II.3 Synchrone ou asynchrone"
bookCollapseSection: true
weight: 3
---

# Chapitre II.3 — Synchrone ou asynchrone, commande ou événement

Quand un service a besoin d'un autre, il a deux façons de le solliciter. Il peut l'**appeler** et attendre sa réponse : c'est le mode synchrone, celui d'une requête HTTP ou gRPC. Il peut aussi lui **envoyer un message** et continuer sans attendre : c'est le mode asynchrone, celui d'un courtier de messages. Le choix décide de qui attend qui, de ce qui tombe quand un service tombe, et de qui doit connaître qui.

## Le fil rouge : le paiement touche quatre services

Quand Ana paie sa commande, quatre services sont concernés : le **paiement** débite sa carte, le **stock** réserve les articles, l'**entrepôt** prépare le colis, le service d'**e-mails** envoie la confirmation. La boutique peut les appeler l'un après l'autre, ou n'appeler que le paiement et publier l'événement `CommandePayee` pour les trois autres.

Un programme Go simule 10 000 paiements répartis sur une heure, avec des services aux latences et aux pannes réalistes :

| Situation | Synchrone | Asynchrone |
|---|---|---|
| Une heure ordinaire | 98,3 % de paiements réussis, 431 ms | 99,9 %, 125 ms |
| L'entrepôt en panne 10 minutes | **82,0 %** réussis | 99,9 % ; 1 827 colis préparés en retard, de 10 min 30 s au plus |
| Les e-mails répondent en 4 s pendant 10 minutes | 99e centile à **4,3 s** | 99e centile à 149 ms |

## Plan du chapitre

1. [L'appel synchrone](synchrone/) : les disponibilités se multiplient, les latences s'additionnent, une lenteur se propage.
2. [Commande ou événement](commande-evenement/) : une intention adressée à quelqu'un, ou un fait annoncé à qui veut l'entendre.
3. [Que choisir](choisir/) : ce qui reste synchrone, ce qui devient asynchrone, et la réponse « 202 Accepted » entre les deux.
