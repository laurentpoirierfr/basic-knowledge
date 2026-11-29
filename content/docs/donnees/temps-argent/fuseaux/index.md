---
title: "I.7.2 Fuseaux et dates métier"
weight: 2
---

# I.7.2 Fuseaux et dates métier

Un instant n'appartient à aucun jour en particulier : il appartient au 28 novembre en UTC et au 29 à Paris. Dès qu'on parle de « ventes du jour », de « rappel à 9 h » ou d'« échéance à la fin du mois », il faut dire **dans quel fuseau**. Ce fuseau est une règle métier, pas un réglage de serveur.

## Les ventes du jour

Trois commandes : la première à 23 h 50 le 28 novembre (heure de Paris), la deuxième à 0 h 30 le 29, la troisième à 23 h 30 le 29. Le rapport des ventes du jour les répartit selon le fuseau de la session qui l'exécute :

![Trois commandes et deux découpages en jours : en UTC, deux commandes tombent le 28 novembre ; à Paris, une seule](minuit.svg)

```text
=== 3. Les ventes du jour dépendent du fuseau de la session
    session     |    jour    | commandes
----------------+------------+-----------
 session en UTC | 2026-11-28 |         2
 session en UTC | 2026-11-29 |         1

     session     |    jour    | commandes
-----------------+------------+-----------
 session à Paris | 2026-11-28 |         1
 session à Paris | 2026-11-29 |         2
```

`passee_le::date` convertit l'instant dans le fuseau de la session, sans le dire. Le même rapport, lancé depuis un poste à Paris et depuis un serveur en UTC, donne deux chiffres d'affaires différents. La correction consiste à **nommer le fuseau du métier** dans la requête :

```sql
SELECT (passee_le AT TIME ZONE 'Europe/Paris')::date AS jour, count(*) AS commandes
FROM commande GROUP BY 1 ORDER BY 1;
```

```text
--- en nommant le fuseau métier, le résultat ne dépend plus de la session
    jour    | commandes
------------+-----------
 2026-11-28 |         1
 2026-11-29 |         2
```

Pour un index qui sert ce regroupement, on indexe la même expression : `CREATE INDEX ON commande (((passee_le AT TIME ZONE 'Europe/Paris')::date))`.

## L'heure d'été

En France, la nuit du 28 au 29 mars 2026, il est 2 h, puis aussitôt 3 h. Le 25 octobre, il est 3 h, puis de nouveau 2 h. Un jour dure donc 23 ou 25 heures deux fois par an :

```text
=== 4. L'heure d'été : le 29 mars 2026 à Paris
 durée du 29 mars | durée du 25 octobre
------------------+---------------------
 23:00:00         | 1 day 01:00:00
```

D'où la différence entre un **jour** et **24 heures**. Le rappel quotidien de 9 h, calculé la veille du changement d'heure :

```text
--- un rappel quotidien à 9 h, la veille du changement d'heure
      rappel du 28      |        + 1 day         |       + 24 hours
------------------------+------------------------+------------------------
 2026-03-28 09:00:00+01 | 2026-03-29 09:00:00+02 | 2026-03-29 10:00:00+02
```

`interval '1 day'` garde l'heure d'horloge, `interval '24 hours'` garde la durée. Les deux sont utiles : « demain à la même heure » est un jour, « dans 24 heures » (l'expiration d'un lien) est une durée. Go fait la même distinction, avec le même résultat :

```go
paris, _ := time.LoadLocation("Europe/Paris")
rappel := time.Date(2026, time.March, 28, 9, 0, 0, 0, paris)
rappel.AddDate(0, 0, 1)       // 2026-03-29 09:00:00 +0200 CEST : le lendemain, même heure
rappel.Add(24 * time.Hour)    // 2026-03-29 10:00:00 +0200 CEST : 24 heures plus tard
```

Certaines heures n'existent pas, d'autres existent deux fois. PostgreSQL ne refuse pas une heure locale impossible : il la décale.

```text
--- 2 h 30 n'existe pas le 29 mars, et existe deux fois le 25 octobre
 29 mars, 2 h 30 saisi  | 25 octobre, 2 h 30 saisi
------------------------+--------------------------
 2026-03-29 03:30:00+02 | 2026-10-25 02:30:00+01
```

Le 25 octobre, il retient la seconde occurrence de 2 h 30, en heure d'hiver. Un traitement planifié « chaque nuit à 2 h 30 » est donc sauté une fois par an et risque de tourner deux fois une autre nuit : on planifie les traitements de nuit hors de la plage de 2 h à 3 h, ou en UTC.

## Fuseaux : les bonnes pratiques

- **Nommer les fuseaux par leur zone** (`'Europe/Paris'`), jamais par un décalage (`'+01'`) : le décalage change deux fois par an, la zone sait quand.
- **Garder la base des fuseaux à jour** : les règles changent par décision politique, et PostgreSQL comme Go s'appuient sur la base IANA (`tzdata`) du système ou de l'image.
- **Régler les serveurs et les sessions en UTC**, et ne convertir qu'à l'affichage ou pour les calculs métier, en nommant le fuseau.

## Les dates métier

Une date de livraison, une échéance de paiement, une date de naissance sont des **jours**, pas des instants. Elles se stockent en `date` et se calculent en jours et en mois :

```text
=== 5. Dates métier : des jours, pas des instants
 31 janvier + 1 mois | fin de février | jours avant Noël
---------------------+----------------+------------------
 2026-02-28 00:00:00 | 2026-02-28     |               25
```

Deux détails à connaître :

- **Un mois après le 31 janvier**, PostgreSQL répond le 28 février (le dernier jour existant). C'est une convention, que le métier doit valider : une échéance « tous les 31 » ne tombe pas le 31 chaque mois.
- **`date + interval` donne un `timestamp`**, pas une date : on reconvertit avec `::date`, comme pour la fin de février.

Les montants posent des problèmes du même ordre, mais en centimes : c'est l'objet de la [page suivante](../argent/).
