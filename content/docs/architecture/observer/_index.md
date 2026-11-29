---
title: "III.7 Observer un système"
bookCollapseSection: true
weight: 7
---

# Chapitre III.7 — Observer un système

Un système découpé en services ([chapitre III.4](../decouper/)), avec des sagas ([III.2](../saga/)), des caches ([III.5](../cache/)) et des messages ([partie II](../../echanges/)), ne se comprend plus en lisant un seul journal. Quand une commande échoue, il faut retrouver son chemin à travers les services, ce qui s'est passé à chaque étape, et savoir si c'est un cas isolé ou une tendance. C'est l'**observabilité** : pouvoir répondre, depuis l'extérieur, à des questions que l'on n'avait pas prévues.

## Le fil rouge : vingt commandes, quatre échecs

Deux services, boutique et paiement, sont instrumentés avec **OpenTelemetry**, le standard ouvert de télémétrie. Ils envoient leurs traces, leurs journaux et leurs métriques à un **collecteur** OpenTelemetry, qui filtre, masque et transmet. La démonstration passe vingt commandes, dont quatre avec une carte refusée, puis relit ce que le collecteur a écrit :

| Ce que montre la démonstration | Résultat |
|---|---|
| La trace d'une commande | 5 étendues dans 2 services, sous un seul `trace_id` |
| La propagation du contexte | l'en-tête `traceparent` porte le `trace_id` de la boutique au paiement |
| Les journaux d'une commande | retrouvés par le `trace_id` de sa trace |
| Partir des erreurs | les 4 traces en échec, et les journaux qui disent pourquoi |
| Ce que fait le collecteur | 3 sondes `/sante` écartées, l'e-mail du client retiré de 20 étendues et de 20 journaux |

## Plan du chapitre

1. [Les trois signaux](signaux/) : traces, journaux, métriques ; ce que chacun dit et ce qu'il coûte.
2. [OpenTelemetry](opentelemetry/) : instrumenter un service Go, propager le contexte, relier les journaux aux traces.
3. [Le collecteur](collecteur/) : récepteurs, traitements, exportateurs ; masquer, filtrer, rester indépendant des outils.
