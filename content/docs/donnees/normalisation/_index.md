---
title: "I.5 Normalisation et dénormalisation"
bookCollapseSection: true
weight: 5
---

# Chapitre I.5 — Normalisation et dénormalisation

Normaliser, c'est ranger chaque fait à un seul endroit, pour qu'il ne puisse jamais se contredire. Dénormaliser, c'est en faire volontairement des copies, pour lire plus vite. Les deux ne s'opposent pas : un bon modèle commence normalisé, puis ajoute des copies là où une mesure les justifie, en sachant comment chacune reste à jour.

## Le fil rouge : le tableau de bord des ventes

La boutique a besoin d'un tableau de bord : le chiffre d'affaires par catégorie sur les trente derniers jours. Sur le modèle normalisé des chapitres précédents, cette requête joint quatre tables et parcourt des centaines de milliers de lignes. Faut-il dénormaliser ? Et si oui, comment ?

Un banc d'essai sur PostgreSQL 18, avec 1,5 million de lignes de commande, répond par des mesures :

| Variante | Lecture du tableau de bord | Écriture de 20 000 lignes | Exactitude |
|---|---|---|---|
| Modèle normalisé | 86 ms | 410 ms | toujours exacte |
| Vue matérialisée | 0,3 ms | 410 ms, plus 1,2 s par rafraîchissement | en retard jusqu'au rafraîchissement |
| Table de synthèse par déclencheur | 0,4 ms | 1 360 ms | toujours exacte |

## Plan du chapitre

1. [Normaliser](normaliser/) : les anomalies d'une table plate, et les formes normales en pratique.
2. [Dénormaliser](denormaliser/) : copie datée ou redondance, et quatre techniques pour tenir une copie à jour.
3. [Mesurer avant de dénormaliser](mesurer/) : le banc d'essai complet, et comment décider.
