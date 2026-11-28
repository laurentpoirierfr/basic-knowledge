---
title: "I.3 Transactions et isolation"
bookCollapseSection: true
weight: 3
aliases:
  - /docs/transactions/
---

# Chapitre I.3 — Transactions et isolation

Une base de données sert plusieurs utilisateurs à la fois. Tant qu'ils ne touchent pas aux mêmes données, tout va bien. Quand deux clients achètent le dernier moulin à café à la même seconde, la base doit décider qui l'obtient, et le code de l'application doit l'avoir prévu.

Les transactions sont l'outil de cette décision. Elles promettent beaucoup (le fameux ACID), mais la promesse d'isolation est plus faible qu'on ne le croit : au niveau par défaut de PostgreSQL, de MySQL ou d'Oracle, certaines anomalies passent sans la moindre erreur. Ce chapitre les montre, les rejoue sur une vraie base, et donne les remèdes.

## Le fil rouge : payer une commande

La boutique des chapitres précédents encaisse une commande. En une transaction, elle doit :

1. créer la commande et ses lignes ;
2. décrémenter le stock de chaque produit, sans descendre sous zéro ;
3. enregistrer l'utilisation du code promo, limité à une fois par client.

Trois situations concurrentes servent d'exemples tout au long du chapitre.

| Situation | Ce qui peut mal tourner |
|---|---|
| Deux clients achètent le dernier moulin | Les deux achats réussissent, pour un seul moulin en stock. |
| Un client ouvre deux onglets et utilise deux fois le code `BIENVENUE` | Le code sert deux fois. |
| Le rapport des ventes du jour tourne pendant que les commandes arrivent | L'en-tête et le détail du rapport ne comptent pas les mêmes commandes. |

## Plan du chapitre

1. [Ce qu'est une transaction](acid/) : les quatre promesses ACID, et où placer les transactions dans le code.
2. [Les anomalies](anomalies/) : lecture sale, lecture non répétable, mise à jour perdue, écriture biaisée.
3. [Niveaux d'isolation et remèdes](isolation/) : ce que chaque niveau garantit réellement, démontré sur PostgreSQL, et comment s'en protéger.

La suite de cette série traitera de l'idempotence, indispensable dès qu'une transaction doit être rejouée, puis du pattern outbox.
