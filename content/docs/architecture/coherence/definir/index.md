---
title: "III.1.1 Ce que « cohérent » veut dire"
weight: 1
---

# III.1.1 Ce que « cohérent » veut dire

Le mot « cohérence » a deux sens en informatique, et ce chapitre ne parle que du second.

- **Le C d'ACID** ([chapitre I.3](../../../donnees/transactions/acid/)) : une transaction respecte les règles de la base (contraintes, clés étrangères).
- **La cohérence des copies** : quand une donnée existe à plusieurs endroits, est-ce qu'une lecture voit toujours sa dernière valeur écrite ?

## Une source, des copies

![La commande est écrite sur le primaire ; ses copies la reçoivent avec un retard de quelques millisecondes à quelques secondes](copies.svg)

Chaque copie a une bonne raison d'exister : le réplica répartit les lectures, le cache évite un aller-retour, la projection et l'index de recherche servent des requêtes que le modèle normalisé sert mal, les autres services ont besoin des événements pour travailler. Chacune a aussi un **retard** sur la source, plus ou moins long, et rarement nul.

Sur le primaire seul, PostgreSQL offre la **cohérence forte** : une transaction validée est visible par toutes les transactions qui commencent après, quelle que soit la connexion. Dès qu'on lit une copie, cette garantie disparaît.

## Les modèles de cohérence

Entre « toujours la dernière valeur » et « la dernière valeur, un jour », il existe des garanties intermédiaires, plus faciles à offrir et souvent suffisantes :

| Garantie | Ce qu'elle promet | Dans la boutique |
|---|---|---|
| **Forte** (linéarisable) | toute lecture voit la dernière écriture validée, partout | lire le stock sur le primaire |
| **Lire ses propres écritures** | un client voit au moins ce qu'**il** vient d'écrire | Ana voit la commande qu'elle vient de payer |
| **Lectures monotones** | un client ne voit jamais une valeur plus ancienne qu'une valeur déjà vue | la commande ne disparaît pas après être apparue |
| **Causale** | si B découle de A, quiconque voit B voit aussi A | qui voit « colis expédié » voit aussi « commande payée » |
| **À terme** | sans nouvelle écriture, toutes les copies finissent par converger | l'index de recherche, quelques secondes après |

Les trois intermédiaires sont des garanties **par client** : elles ne disent rien de ce que voient les autres, et c'est souvent tout ce qu'un utilisateur remarque. Ana ne sait pas si Bob voit déjà sa commande ; elle sait très bien si elle-même ne la voit pas.

## Ce que dit le théorème CAP

Le théorème CAP est souvent résumé par « cohérence, disponibilité, tolérance au partitionnement : choisissez-en deux ». Ce résumé est trompeur. Ce que dit le théorème :

> Quand le réseau est **coupé** entre deux copies (une partition), un système doit choisir : refuser de répondre pour rester cohérent, ou répondre avec des données peut-être périmées pour rester disponible.

La partition n'est pas un choix : un réseau finit toujours par se couper. Le choix ne porte que sur le comportement **pendant** la coupure. Le prolongement PACELC complète ce qui se passe le reste du temps : **sinon** (*else*), sans partition, il faut encore choisir entre la **latence** et la **cohérence**. Attendre qu'un réplica confirme chaque écriture rend la lecture cohérente, et chaque écriture plus lente.

PostgreSQL rend ce choix explicite : par défaut, la réplication est **asynchrone** (le primaire valide sans attendre le réplica : latence faible, réplica en retard). Le paramètre `synchronous_commit = remote_apply`, avec un réplica synchrone, fait attendre au primaire que le réplica ait **appliqué** la transaction : le réplica devient cohérent pour les lectures, chaque validation coûte un aller-retour de plus, et si le réplica tombe, les écritures attendent.

La [page suivante](../anomalies/) montre ce que le retard d'un réplica fait voir à l'utilisateur.
