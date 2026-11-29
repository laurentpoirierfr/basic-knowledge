---
title: "II.3.1 L'appel synchrone"
weight: 1
---

# II.3.1 L'appel synchrone

L'appel synchrone est le plus naturel à écrire : la boutique appelle le paiement, attend la réponse, appelle le stock, attend, et ainsi de suite. Le code se lit comme une suite d'instructions, et une erreur remonte comme une erreur ordinaire. Mais il crée un **couplage dans le temps** : pour que la boutique réponde, tous les services appelés doivent répondre, **maintenant**.

![Le client attend la somme des quatre appels en synchrone, 430 ms, et le paiement seul en asynchrone, 125 ms](chaine.svg)

## Les disponibilités se multiplient

Si chaque service répond dans 99,9 % des cas, une chaîne de quatre services ne répond pas dans 99,9 % des cas. Elle répond quand **tous** répondent :

```text
99,9 % × 99,9 % × 99,5 % × 99 % = 98,3 %
```

Chaque service ajouté à la chaîne la rend moins disponible que le moins disponible d'entre eux. La simulation le confirme :

```text
=== 1. Une heure ordinaire
  disponibilité théorique de la chaîne synchrone : 98.31 %
  synchrone   réussies  98.3 %  latence médiane  431ms  p99  1.044s
  asynchrone  réussies  99.9 %  latence médiane  125ms  p99   149ms  effets en retard  164 (max 1m30s)
```

Sur 10 000 paiements, environ 170 échouent en synchrone, contre une dizaine en asynchrone. La différence, ce sont des ventes perdues parce que le stock, l'entrepôt ou le service d'e-mails n'a pas répondu, alors que la carte aurait pu être débitée et la commande enregistrée.

## Les latences s'additionnent

Le client attend la somme des appels : 120 + 30 + 80 + 200 = 430 ms. Et il attend surtout **le plus lent des cas** : avec 1 % d'appels cinq fois plus lents sur chaque service, la probabilité qu'au moins un des quatre le soit monte à 4 %, et le 99e centile passe à plus d'une seconde.

## Une panne ou une lenteur se propage

Quand l'entrepôt tombe dix minutes, tous les paiements de ces dix minutes échouent :

```text
=== 2. L'entrepôt est en panne 10 minutes
  synchrone   réussies  82.0 %  latence médiane  440ms  p99  2.173s
  asynchrone  réussies  99.9 %  latence médiane  125ms  p99   149ms  effets en retard 1827 (max 10m30s)
```

Pire qu'une panne : une **lenteur**. Un service en panne répond vite par une erreur ; un service lent garde la connexion ouverte. Quand le service d'e-mails met 4 secondes à répondre, chaque paiement attend 4 secondes de plus :

```text
=== 3. Le service d'e-mails répond en 4 s pendant 10 minutes
  synchrone   réussies  98.4 %  latence médiane  440ms  p99  4.262s
  asynchrone  réussies  99.9 %  latence médiane  125ms  p99   149ms  effets en retard  163 (max 1m0s)
```

Pendant ce temps, les requêtes s'accumulent dans la boutique, qui garde ses connexions, sa mémoire et ses fils d'exécution occupés. Si elle n'a pas de délai d'attente, ou un délai trop long, elle finit par ne plus répondre du tout : la lenteur d'un service secondaire a mis le site entier à terre. C'est la **panne en cascade**.

## Se protéger, quand on reste synchrone

L'appel synchrone reste souvent le bon choix (voir la [page II.3.3](../choisir/)). On le protège alors :

- **un délai d'attente sur chaque appel**, court et adapté à ce que l'appelé fait d'habitude, jamais la valeur par défaut, souvent infinie ;
- **un disjoncteur** (*circuit breaker*), qui cesse d'appeler un service en échec pendant un moment, et répond aussitôt par une erreur ou un repli ;
- **un repli** : afficher la page produit sans les recommandations quand le service de recommandations ne répond pas ;
- **des rejeux mesurés**, avec délai croissant et gigue, et seulement pour des opérations idempotentes ([chapitre II.1](../../idempotence/rejeu/)).

Ces protections limitent les dégâts ; elles ne suppriment pas le couplage. Pour le supprimer, la boutique doit cesser d'attendre : c'est le message asynchrone, objet de la [page suivante](../commande-evenement/).
