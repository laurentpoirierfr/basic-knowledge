---
title: "III.8.2 Réessayer sans aggraver"
weight: 2
---

# III.8.2 Réessayer sans aggraver

## Ce qui se réessaie

Beaucoup d'échecs sont **passagers** : une connexion coupée, un service qui redémarre, une surcharge d'une seconde. Une nouvelle tentative les efface. Trois conditions :

- **L'erreur est temporaire.** `503 Service Unavailable`, `429 Too Many Requests`, un délai d'attente, une connexion refusée : oui. `400`, `404`, `422` : non, la même requête échouera de la même façon ([chapitre II.5](../../../echanges/erreurs-api/codes-http/)).
- **L'opération est idempotente**, ou rendue telle par une clé d'idempotence ([chapitre II.1](../../../echanges/idempotence/cle/)). Un délai d'attente ne dit pas si le paiement a été fait : le rejouer sans clé, c'est risquer de débiter deux fois.
- **Le nombre de tentatives est borné**, et il reste du temps dans le budget de la requête.

## L'attente exponentielle, avec gigue

On n'enchaîne pas les tentatives : on attend, de plus en plus longtemps (1, 2, 4, 8… fois une base), pour laisser au service le temps de se remettre. Et l'on ajoute une part **aléatoire**, la **gigue** : sans elle, mille clients qui ont échoué au même instant réessaient tous au même instant, et recréent la surcharge.

```go
attente := base << (i - 1)                                          // 1, 2, 4, 8… fois la base
attente = attente/2 + time.Duration(r.Int64N(int64(attente/2)+1)) // gigue : entre la moitié et le tout
```

Sur un service qui échoue 30 % du temps, au hasard :

```text
=== 2. Réessayer sur un service qui échoue 30 % du temps (1 000 commandes)
1 tentative(s) au plus :  71.0 % de commandes réussies, 1000 appels au service (1.00 par commande)
2 tentative(s) au plus :  92.5 % de commandes réussies, 1288 appels au service (1.29 par commande)
3 tentative(s) au plus :  98.0 % de commandes réussies, 1370 appels au service (1.37 par commande)
4 tentative(s) au plus :  99.6 % de commandes réussies, 1392 appels au service (1.39 par commande)
```

Trois tentatives font passer de 71 % à 98 % de réussite, pour 37 % d'appels en plus. Les chiffres suivent le calcul : avec des échecs indépendants à 30 %, la probabilité d'échouer trois fois est 0,3³ ≈ 2,7 %.

## La tempête de tentatives

Les tentatives ne sont un remède que si l'échec est passager. Quand le service est **vraiment** en panne, elles multiplient sa charge au pire moment. Et quand chaque couche réessaie, les multiplications se composent :

![La tempête de nouvelles tentatives : la boutique, le service commande et le paiement réessaient chacun 3 fois, et la banque en panne reçoit 27 requêtes pour une seule commande](tempete.svg)

```text
=== 3. La tempête : boutique → commande → paiement → banque en panne
chaque couche réessaie 3 fois     : 1 commande → 27 appels à la banque en panne
seule la boutique réessaie 3 fois : 1 commande →  3 appels à la banque en panne
```

La règle : **réessayer à un seul étage**, en général au plus près de l'origine de la requête ; les couches intermédiaires renvoient l'échec tel quel. Certaines équipes ajoutent un **budget de tentatives** : pas plus de 10 % de requêtes en plus au total, quel que soit le nombre d'échecs.

## Le coupe-circuit

Quand un service est en panne, chaque appel attend son délai d'attente avant d'échouer. Le **coupe-circuit** (*circuit breaker*) le constate et coupe court :

![Les trois états d'un coupe-circuit : fermé, il laisse passer ; après 5 échecs, il s'ouvre et refuse aussitôt ; après 500 ms, il laisse passer un appel d'essai, et se referme s'il réussit](coupe-circuit.svg)

- **Fermé** : les appels passent ; on compte les échecs consécutifs.
- **Ouvert** : après un seuil d'échecs, les appels sont refusés **immédiatement**, sans toucher au service.
- **Semi-ouvert** : après une pause, un appel d'essai passe ; s'il réussit, le circuit se referme ; sinon, il se rouvre pour une nouvelle pause.

La démonstration simule deux secondes, une commande toutes les 10 ms, avec un paiement en panne de 500 à 1 500 ms :

```text
=== 4. Coupe-circuit : panne du paiement de 500 à 1 500 ms (seuil 5 échecs, pause 500 ms)
sans coupe-circuit : 200 appels au paiement, 100 délais d'attente de 100 ms,   0 refus immédiats
   t =  540 ms : 5 échecs de suite : ouvert pour 500 ms
   t = 1040 ms : appel d'essai en échec : ouvert pour 500 ms de plus
   t = 1540 ms : appel d'essai réussi : fermé
avec coupe-circuit : 102 appels au paiement,   6 délais d'attente de 100 ms,  98 refus immédiats
```

Les commandes échouent toujours pendant la panne : le coupe-circuit ne répare rien. Mais elles échouent en un instant au lieu d'attendre 100 ms chacune, et le paiement, qui essaie de redémarrer, reçoit 6 requêtes au lieu de 100. On peut aussi, pendant que le circuit est ouvert, servir une **réponse de repli** ([page suivante](../proteger/)).

Le défaut du coupe-circuit est de réagir avec un temps de retard : 40 ms à la fermeture (cinq échecs), et jusqu'à 500 ms pour constater le retour du service. Le seuil et la pause se règlent d'après les mesures, comme le délai d'attente.

La [page suivante](../proteger/) passe de l'autre côté : comment un service se protège de ses appelants.
