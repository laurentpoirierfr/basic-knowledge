---
title: "III.8 Résilience"
bookCollapseSection: true
weight: 8
---

# Chapitre III.8 — Résilience

Dans un système découpé en services ([chapitre III.4](../decouper/)), une panne n'est jamais totale : un service répond lentement, un autre échoue une fois sur trois, un troisième redémarre. La **résilience**, c'est l'art de faire en sorte qu'une panne partielle reste partielle : qu'elle ne bloque pas tout le reste, ne s'aggrave pas sous les nouvelles tentatives, et se résorbe d'elle-même.

## Le fil rouge : le paiement va mal

Le service de paiement de la boutique a des soucis : parfois lent, parfois en échec, parfois en panne complète pendant une seconde. Et un client trop pressé envoie trois fois plus de requêtes que prévu. La démonstration, écrite en Go, mesure chaque remède :

| Problème | Sans remède | Avec remède |
|---|---|---|
| Paiement qui répond en 1 s | chaque commande attend 1 s | délai d'attente : abandon après 0,1 s |
| 30 % d'échecs passagers | 71 % de commandes réussies | 3 tentatives avec attente : 98 %, pour 1,37 appel par commande |
| Trois couches qui réessaient | 27 appels à la banque en panne pour 1 commande | réessayer à un seul étage : 3 |
| Panne d'une seconde | 100 appels qui attendent leur délai | coupe-circuit : 6, et 98 refus immédiats |
| Un client envoie 300 requêtes par seconde | toutes acceptées, le service sature | seau à jetons : 109 acceptées, 191 refusées en `429` |

## Plan du chapitre

1. [Les pannes partielles](pannes-partielles/) : pourquoi un service lent est pire qu'un service arrêté, et le délai d'attente.
2. [Réessayer sans aggraver](reessayer/) : l'attente exponentielle avec gigue, la tempête de tentatives, le coupe-circuit.
3. [Protéger un service](proteger/) : limiter le débit, cloisonner, délester, se dégrader avec mesure.
