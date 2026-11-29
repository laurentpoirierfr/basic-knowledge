---
title: "II.7.1 La pagination par décalage"
weight: 1
---

# II.7.1 La pagination par décalage

## `LIMIT` et `OFFSET`

La pagination la plus simple traduit un numéro de page en décalage :

```sql
-- page n, 20 par page
SELECT id, cree_le FROM commande
ORDER BY cree_le DESC, id DESC
LIMIT 20 OFFSET (n - 1) * 20;
```

Côté API : `GET /commandes?page=3&taille=20`. C'est lisible, on peut sauter directement à la page 37, et afficher « page 3 sur 50 000 ». Pour les premières pages, c'est parfait.

## Ce que coûte `OFFSET`

`OFFSET` ne **saute** pas les lignes : il les **lit**, puis les jette. Pour afficher la page 25 000, PostgreSQL parcourt l'index du tri depuis le début, compte 499 980 entrées, et rend les 20 suivantes.

![OFFSET parcourt et jette toutes les entrées qui précèdent la page ; le curseur descend directement dans l'index jusqu'à la position où reprendre](offset-curseur.svg)

```text
=== 1 et 2. Afficher une page de 20 commandes, les plus récentes d'abord
page   | OFFSET : lignes lues, durée           | curseur : lignes lues, durée
     1 |        20 lignes, moins de 1 ms        |  20 lignes, moins de 1 ms
  1000 |     20000 lignes, environ 3 ms         |  20 lignes, moins de 1 ms
 25000 |    500000 lignes, environ 109 ms       |  20 lignes, moins de 1 ms
 50000 |   1000000 lignes, environ 187 ms       |  20 lignes, moins de 1 ms
```

Le coût croît **linéairement** avec la profondeur. Les humains vont rarement au-delà de la page 10 ; mais les robots d'indexation, les exports et les scripts de synchronisation parcourent tout, et chaque page leur coûte un peu plus que la précédente. Parcourir les 50 000 pages lit au total 25 milliards d'entrées d'index.

Afficher « page 3 sur 50 000 » a aussi un prix : `SELECT count(*)` parcourt toute la table (ou tout un index) à chaque appel. Sur une grosse table, on l'évite, on le met en cache ([chapitre III.5](../../../architecture/cache/)), ou on affiche une estimation (`reltuples` dans `pg_class`).

## Les lignes répétées ou sautées

Le second défaut est plus sournois. Entre deux pages, la table change : une commande arrive, une autre est supprimée. Les **positions** se décalent, et la page suivante ne commence plus là où la précédente s'est arrêtée :

![Une commande arrive entre deux pages : avec OFFSET, la page 2 commence par la dernière commande de la page 1 ; avec un curseur, elle reprend après](doublon.svg)

```text
=== 3. Une commande arrive entre deux pages
Ana lit la page 1 ; une nouvelle commande arrive ; Ana demande la page 2
OFFSET 20 : la page 2 commence par 999981, déjà vue en page 1 ; commandes en double : 1
curseur   : la page 2 commence par 999980, la suivante ; commandes en double : 0
```

Dans une interface, un doublon agace. Dans un export ou une synchronisation, une ligne **sautée** (après une suppression) est une donnée perdue sans que personne ne le sache.

## Quand `OFFSET` convient

- des tables **petites**, ou des résultats déjà filtrés à quelques centaines de lignes ;
- des écrans où l'on **saute à une page** précise, et où un doublon occasionnel est sans conséquence ;
- jamais pour les exports, les synchronisations, ni les listes qui défilent sans fin.

La [page suivante](../curseur/) montre l'alternative : reprendre après la dernière ligne vue.
