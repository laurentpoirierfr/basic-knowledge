---
title: "II.1 Idempotence et rejeux"
bookCollapseSection: true
weight: 1
aliases:
  - /docs/idempotence/
---

# Chapitre II.1 — Idempotence et rejeux

Dans un système réparti, un appel peut toujours échouer sans qu'on sache s'il a eu lieu. La seule réponse raisonnable est de recommencer. Mais recommencer un paiement, c'est risquer de débiter deux fois.

Une opération est **idempotente** quand l'exécuter plusieurs fois a le même effet que l'exécuter une seule fois. C'est la propriété qui rend les rejeux sans danger : les rejeux du navigateur, ceux du client HTTP, ceux de la file de messages, et la transaction `SERIALIZABLE` qu'il fallait rejouer au [chapitre I.3](../../donnees/transactions/isolation/).

## Le fil rouge : le bouton « Payer »

Le client valide son panier depuis son téléphone, dans le train. La boutique débite sa carte, crée la commande, et répond. Mais le train entre dans un tunnel : la réponse n'arrive jamais. Le navigateur affiche une erreur, et le client appuie de nouveau sur « Payer ».

Ce chapitre suit cette requête rejouée, du problème à sa solution, et démontre chaque cas sur PostgreSQL.

## Plan du chapitre

1. [Pourquoi on rejoue](pourquoi/) : les trois façons dont un appel échoue, d'où viennent les rejeux, et ce que dit HTTP de l'idempotence.
2. [Rendre une opération idempotente](cle/) : l'idempotence naturelle, la clé d'idempotence, la déduplication des messages, avec une démonstration sur PostgreSQL.
3. [Rejouer sans aggraver](rejeu/) : quoi rejouer, à quel rythme, et pourquoi il faut de la gigue.

Le chapitre suivant de cette série traitera du pattern outbox, qui s'appuie sur la déduplication vue ici.
