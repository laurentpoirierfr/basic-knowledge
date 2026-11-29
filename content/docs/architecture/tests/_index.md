---
title: "III.9 Tester un système"
bookCollapseSection: true
weight: 9
---

# Chapitre III.9 — Tester un système

Un test ne prouve pas que le code est juste : il prouve qu'un cas précis se comporte comme prévu, et il prévient quand cela change. Toute la question est de choisir **quels cas**, **à quel étage**, et **contre quoi** : une vraie base ou un faux, le vrai service voisin ou une promesse écrite. Un test qui passe contre un faux qui ment est pire que pas de test : il rassure à tort.

## Le fil rouge : la commande, du calcul au paiement

La boutique calcule le total d'une commande, l'enregistre dans PostgreSQL, et appelle le service de paiement d'une autre équipe. La démonstration teste chacun de ces étages en Go :

| Étage | Ce que montre la démonstration |
|---|---|
| Domaine | un test piloté par table : 6 cas, dont les cas limites du franco et de l'arrondi, en moins de 0,01 s |
| Dépôt | la même suite de 4 cas contre trois dépôts : le faux fidèle et PostgreSQL la passent, le faux naïf échoue sur 3 cas |
| Intégration | un vrai PostgreSQL 18, démarré dans un conteneur jetable par testcontainers, en 3 à 4 s |
| Contrat | le paiement renomme un champ : ses propres tests passent, le contrat de la boutique échoue |

## Plan du chapitre

1. [Que tester, à quel prix](pyramide/) : la pyramide des tests, et les tests pilotés par table.
2. [Une vraie base dans les tests](vraie-base/) : le faux qui ment, la suite commune, les conteneurs jetables.
3. [Les tests de contrat](contrats/) : tester deux services sans les démarrer ensemble.
