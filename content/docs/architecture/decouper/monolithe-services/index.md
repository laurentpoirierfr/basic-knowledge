---
title: "III.4.1 Monolithe, modules, services"
weight: 1
---

# III.4.1 Monolithe, modules, services

## Trois formes

![Trois façons d'organiser la boutique : un monolithe, un monolithe modulaire, des services ; plus on s'éloigne vers la droite, plus chaque appel coûte, et plus chaque morceau est indépendant](formes.svg)

- Le **monolithe** : un programme, une base, et aucune frontière. Tout code peut appeler tout code, toute requête peut joindre toute table. C'est rapide à écrire, et cela devient vite un plat de spaghettis.
- Le **monolithe modulaire** : toujours un programme et une base, mais découpés en **modules** dont les frontières sont tenues : chaque module a ses tables, une API publique, et les autres ne passent que par elle.
- Les **services** : chaque module devient un programme à part, avec sa base, déployé seul, joint par le réseau.

Le problème des équipes de la boutique n'est pas le nombre de programmes : c'est l'absence de frontières. Le monolithe modulaire le règle, sans payer le réseau.

## Ce que coûte une frontière réseau

Un appel de fonction devient une requête HTTP. La démonstration appelle le même module catalogue des deux façons, sur la même machine, avec une connexion gardée ouverte :

```text
=== 1. Appeler le module catalogue : en mémoire ou par HTTP
appel en mémoire (même programme)           : environ 13 ns
appel HTTP (même machine, connexion gardée) : environ 77 µs, soit environ 5900 fois plus
et ce, sans réseau réel, sans TLS, sans base, sans panne
```

Sur trois exécutions, l'appel en mémoire a pris de 10 à 14 ns, l'appel HTTP de 72 à 86 µs : le rapport varie de 5 900 à 7 400. Entre deux machines, avec TLS, il faut compter plutôt une à quelques millisecondes. Une page qui faisait cinquante appels de fonction peut-elle faire cinquante appels réseau ?

La latence n'est que le premier coût. Chaque service appelé peut aussi **tomber**, et les pannes s'additionnent. Avec des services disponibles chacun 99 % du temps, et des pannes indépendantes :

```text
=== 2. Chaque service appelé ajoute ses pannes (chacun disponible à 99 %)
1 service(s) appelé(s) : 99.01 % de commandes réussies (calcul : 99.00 %),   992 perdues sur 100000
3 service(s) appelé(s) : 96.93 % de commandes réussies (calcul : 97.03 %),  3070 perdues sur 100000
5 service(s) appelé(s) : 95.05 % de commandes réussies (calcul : 95.10 %),  4950 perdues sur 100000
8 service(s) appelé(s) : 92.29 % de commandes réussies (calcul : 92.27 %),  7713 perdues sur 100000
```

La disponibilité d'une chaîne d'appels synchrones est le **produit** des disponibilités : 0,99⁸ ≈ 92 %. D'où les remèdes vus plus tôt : appeler en asynchrone ce qui peut attendre ([chapitre II.3](../../../echanges/sync-async/)), réessayer de façon idempotente ([chapitre II.1](../../../echanges/idempotence/)).

## La liste complète des coûts

Passer de modules à services, c'est aussi :

- **Perdre la transaction** : ce qui tenait dans un `BEGIN … COMMIT` devient une saga, avec ses compensations ([chapitre III.2](../../saga/)).
- **Perdre la jointure** : une requête sur deux tables de deux services devient deux appels, ou une copie de données, en retard ([chapitre III.1](../../coherence/)).
- **Gérer des versions** : l'API entre deux services ne change plus d'un seul commit ; il faut la faire évoluer sans casser ([chapitre II.4](../../../echanges/evolution-api/)).
- **Exploiter davantage** : un déploiement, une supervision, des journaux et des alertes par service, et le traçage d'une requête qui les traverse tous.

## Ce que l'on gagne

En échange, chaque service se **déploie seul**, **monte en charge seul**, peut être écrit dans une autre technologie, et une équipe peut le faire évoluer sans coordonner chaque mise en production avec les autres. Ces gains sont réels quand plusieurs équipes travaillent en parallèle, ou quand une partie du système a des besoins de charge très différents du reste.

La règle qui en découle : **des modules d'abord, des services quand une raison précise le justifie**. Encore faut-il bien placer les frontières : c'est l'objet de la [page suivante](../ou-couper/).
