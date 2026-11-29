---
title: "III.1 Cohérence forte ou à terme"
bookCollapseSection: true
weight: 1
---

# Chapitre III.1 — Cohérence forte ou cohérence à terme

Tant qu'une donnée n'existe qu'à un seul endroit, la lire donne toujours sa dernière valeur. Dès qu'elle est copiée (un réplica pour répartir les lectures, un cache, une projection, un index de recherche, un autre service qui reçoit un événement), une lecture peut tomber sur une copie qui n'est pas encore à jour. C'est la **cohérence à terme** : toutes les copies finiront par converger, mais pas au même instant.

Les chapitres précédents l'ont rencontrée plusieurs fois sans s'y arrêter : la vue matérialisée en retard du [chapitre I.5](../../donnees/normalisation/), les événements traités plus tard du [chapitre II.3](../../echanges/sync-async/). Ce chapitre la regarde en face : ce qu'elle fait voir à l'utilisateur, comment la rendre supportable, et quand l'éviter.

## Le fil rouge : « Mes commandes »

La boutique a grandi. Pour soulager sa base, les lectures passent sur un **réplica** : une copie que PostgreSQL tient à jour en continu à partir du journal du primaire. Ana paie sa commande, puis ouvre la page « Mes commandes ».

La démonstration monte une vraie réplication PostgreSQL 18, avec un réplica qui applique le journal avec 2 secondes de retard, pour rendre le décalage visible :

| Scénario | Ce que voit Ana |
|---|---|
| La page lit sur le réplica, juste après le paiement | aucune commande ; elle apparaît après environ 2 s |
| Un répartiteur alterne entre le primaire et le réplica | la commande apparaît, disparaît, réapparaît |
| Relire sur le primaire après une écriture | la commande, tout de suite |
| Attendre sur le réplica la position de l'écriture dans le journal | la commande, après environ 2 s d'attente |

## Plan du chapitre

1. [Ce que « cohérent » veut dire](definir/) : la source et ses copies, les modèles de cohérence, et ce que dit vraiment le théorème CAP.
2. [Ce que l'utilisateur voit](anomalies/) : lire ses propres écritures, des lectures qui reculent, et les remèdes, démontrés sur PostgreSQL.
3. [Que choisir](choisir/) : la cohérence forte là où elle compte, le retard ailleurs, affiché et mesuré.
