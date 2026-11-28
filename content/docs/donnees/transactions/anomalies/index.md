---
title: "I.3.2 Les anomalies"
weight: 2
aliases:
  - /docs/transactions/anomalies/
---

# I.3.2 Les anomalies de concurrence

Une anomalie est un résultat qu'aucune exécution l'une après l'autre des mêmes transactions n'aurait pu produire. Si A puis B, ou B puis A, vend un seul moulin, mais que A et B en même temps en vendent deux, il y a anomalie.

Chaque anomalie est illustrée par la boutique. La [page suivante](../isolation/) les rejoue sur PostgreSQL à chaque niveau d'isolation.

## Lecture sale

Une transaction lit une donnée qu'une autre a écrite **sans l'avoir encore validée**.

Le client A passe une commande, et sa transaction a déjà décrémenté le stock à 0. Avant qu'elle ne valide, le client B consulte la fiche produit et lit « rupture de stock ». Puis la transaction de A échoue et s'annule : le moulin était disponible, mais B a renoncé.

PostgreSQL n'autorise jamais la lecture sale, même au niveau `READ UNCOMMITTED`, qu'il traite comme `READ COMMITTED`. MySQL et SQL Server l'autorisent à ce niveau.

## Lecture non répétable et lecture fantôme

Une transaction lit deux fois les mêmes données et obtient deux résultats différents, parce qu'une autre transaction a validé entre-temps.

- **Lecture non répétable** : une ligne déjà lue a changé. Le prix d'un produit lu au début du calcul n'est plus le même à la fin.
- **Lecture fantôme** : de nouvelles lignes répondent au même critère. Le rapport des ventes compte 10 commandes pour son en-tête, une commande est validée, et le détail en liste 11.

Le rapport est alors faux, sans aucune erreur : son total ne correspond pas à son détail.

## Mise à jour perdue

Deux transactions lisent la même valeur, calculent chacune une nouvelle valeur **dans l'application**, puis l'écrivent. La seconde écriture écrase la première.

![Chronologie de la mise à jour perdue : A et B lisent un stock de 1, A écrit 0 et valide, B attend puis écrit 0 à son tour ; deux ventes sont enregistrées pour un seul moulin](mise-a-jour-perdue.svg)

Le piège tient au calcul hors de la base. Le code lit `stock = 1`, calcule `1 - 1 = 0`, puis envoie `UPDATE produit SET stock = 0`. La base reçoit une valeur, pas une intention : elle ne peut pas savoir que ce 0 repose sur une lecture devenue fausse.

La contrainte `CHECK (stock >= 0)` ne sert à rien ici, puisque les deux transactions écrivent 0. C'est une valeur valide.

## Écriture biaisée

Deux transactions lisent le même ensemble de données, vérifient chacune une règle, puis écrivent **des lignes différentes**. Chaque écriture est correcte prise seule, mais ensemble elles violent la règle.

![Chronologie de l'écriture biaisée : A et B comptent zéro utilisation du code promo, insèrent chacune une utilisation et valident ; le code est utilisé deux fois](ecriture-biaisee.svg)

Le client a deux onglets ouverts et valide ses deux paniers avec le code `BIENVENUE`. Chaque transaction vérifie que le code n'a pas encore servi (`count(*) = 0`), puis enregistre son utilisation. Aucune ligne n'est modifiée par les deux, donc aucun verrou n'entre en conflit : la base ne voit rien.

L'écriture biaisée (*write skew*) est l'anomalie la plus sournoise. Elle traverse le niveau `REPEATABLE READ` de PostgreSQL et le niveau `SERIALIZABLE` d'Oracle, qui n'est en réalité qu'un isolement par instantané.

## Synthèse

| Anomalie | Ce qui se passe | Dans la boutique |
|---|---|---|
| Lecture sale | On lit une écriture non validée | Rupture affichée pour une commande qui sera annulée |
| Lecture non répétable | Une ligne relue a changé | Le prix change pendant le calcul du total |
| Lecture fantôme | De nouvelles lignes apparaissent | Le rapport compte 10 commandes puis en détaille 11 |
| Mise à jour perdue | Une écriture calculée sur une lecture périmée écrase l'autre | Deux ventes pour le dernier moulin |
| Écriture biaisée | Deux écritures disjointes violent ensemble une règle | Code promo utilisé deux fois |

La norme SQL ne définit que les trois premières. Les deux dernières, les plus fréquentes en pratique, ne figurent pas dans sa définition des niveaux d'isolation : c'est pourquoi un même nom de niveau protège plus ou moins selon la base.
