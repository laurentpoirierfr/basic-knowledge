---
title: "I.7 Le temps et l'argent"
bookCollapseSection: true
weight: 7
---

# Chapitre I.7 — Le temps et l'argent

Toute application manipule des dates et des montants, et les deux ont l'air simples. Ils ne le sont pas : une date sans fuseau ne désigne pas un instant précis, un jour ne dure pas toujours 24 heures, et `0,1 + 0,2` ne vaut pas `0,3` en virgule flottante. Ces erreurs ne font pas planter le programme : elles faussent un rapport de ventes ou une facture d'un centime, et on ne les découvre qu'en comptabilité.

## Le fil rouge : la clôture de la journée

Chaque soir, la boutique calcule ses ventes du jour et édite ses factures. Une matinée de démonstration suffit à tout faire dérailler :

| Situation | Ce qui peut mal tourner |
|---|---|
| Ana commande à 0 h 30, heure de Paris | La commande est comptée la veille par un serveur réglé en UTC. |
| Le rappel « votre panier vous attend » part chaque jour à 9 h | Le lendemain du passage à l'heure d'été, il part à 10 h. |
| Trois articles à 0,99 € HT, TVA à 20 % | La TVA vaut 0,60 € ou 0,59 € selon l'endroit où l'on arrondit. |
| Une remise de 10 € répartie sur trois lignes | Les lignes totalisent 9,99 €. |

Deux démonstrations rejouent ces situations : une sur PostgreSQL 18 pour le temps, un programme Go pour l'argent.

| Constat | Résultat |
|---|---|
| Le même instant, écrit par deux serveurs dans une colonne `timestamp` | deux valeurs : `2026-11-28 23:30` et `2026-11-29 00:30` |
| Les ventes du 28 novembre | 2 commandes selon une session en UTC, 1 selon une session à Paris |
| Durée du 29 mars 2026 à Paris | 23 heures |
| 1 000 000 × 0,10 € en virgule flottante | 100 000,000 001 332 88 € |
| Arrondir 1,005 € au centime en `float64` | 1,00 € au lieu de 1,01 € |

## Plan du chapitre

1. [Un instant ou une date](instant/) : `timestamptz`, `timestamp` et `date`, et ce que chacun signifie vraiment.
2. [Fuseaux et dates métier](fuseaux/) : le jour d'une vente, l'heure d'été, les intervalles et les échéances.
3. [L'argent](argent/) : pourquoi pas `float`, `numeric` ou centimes entiers, où arrondir, comment répartir sans perdre de centime.
