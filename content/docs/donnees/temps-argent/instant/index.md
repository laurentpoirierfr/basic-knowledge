---
title: "I.7.1 Un instant ou une date"
weight: 1
---

# I.7.1 Un instant ou une date

« Ana a commandé le 29 novembre à 0 h 30. » Cette phrase mélange deux choses : un **instant**, le moment précis où la commande a été validée, et sa **représentation** dans un fuseau horaire, celui de Paris. À New York, au même instant, il était 18 h 30 la veille. Le choix du type de colonne dit laquelle des deux on enregistre.

## Trois types, trois sens

![timestamptz désigne un instant, affiché selon le fuseau ; timestamp est une heure d'horloge sans fuseau ; date est un jour du calendrier](types.svg)

| Type | Ce qu'il représente | Exemple dans la boutique |
|---|---|---|
| `timestamptz` | un instant, valable partout | le moment où une commande est passée, un paiement accepté |
| `date` | un jour du calendrier, sans heure | la date de livraison prévue, une date d'échéance, une date de naissance |
| `timestamp` | une heure d'horloge, sans fuseau | l'heure d'ouverture du magasin, « 9 h », quel que soit le jour |

Le nom de `timestamptz` (*timestamp with time zone*) trompe : PostgreSQL **ne stocke pas de fuseau**. Il convertit la valeur reçue en un instant UTC, sur 8 octets, et la reconvertit à l'affichage dans le fuseau de la session (le paramètre `TimeZone`). Le même instant s'affiche donc différemment selon qui le lit :

```text
=== 1. Un instant, trois affichages
 id |    affiché à Paris
----+------------------------
  2 | 2026-11-29 00:30:00+01

 id |     affiché en UTC
----+------------------------
  2 | 2026-11-28 23:30:00+00

 id |   affiché à New York
----+------------------------
  2 | 2026-11-28 18:30:00-05
```

Si le fuseau d'origine compte (l'heure locale d'un client à l'étranger, pour lui écrire à une heure décente), on l'enregistre à part, dans une colonne `text` avec un nom de zone : `'Europe/Paris'`.

## `timestamp` : l'erreur la plus fréquente

`timestamp` (*without time zone*) enregistre des chiffres, sans dire à quel fuseau ils appartiennent. Deux serveurs qui écrivent le même instant, l'un réglé en UTC, l'autre à Paris, produisent deux valeurs différentes :

```text
=== 2. timestamp sans fuseau : le même instant, deux valeurs
     serveur     |      passee_le      |    jour
-----------------+---------------------+------------
 serveur en UTC  | 2026-11-28 23:30:00 | 2026-11-28
 serveur à Paris | 2026-11-29 00:30:00 | 2026-11-29
```

Rien, dans la base, ne permet de savoir laquelle est la bonne : l'information du fuseau est perdue à l'écriture. Une colonne `timestamp` qui enregistre des événements finit toujours ainsi, au premier changement d'hébergement, de configuration de serveur ou de conteneur.

> [!WARNING]
> Pour tout événement (création, paiement, connexion, envoi), utilisez `timestamptz`. `timestamp` ne convient qu'à une heure d'horloge voulue indépendante du fuseau, ce qui est rare.

## Côté application et API

- **En Go**, `pgx` lit un `timestamptz` en `time.Time`, qui porte un instant et un fuseau d'affichage. On compare et on stocke des instants ; on ne choisit un fuseau qu'au moment d'afficher : `t.In(paris)`.
- **Dans une API**, un instant voyage au format RFC 3339, **avec son décalage** : `"2026-11-29T00:30:00+01:00"` ou `"2026-11-28T23:30:00Z"`. Jamais `"2026-11-29 00:30"`, qui pose le même problème que `timestamp`.
- **Une date métier** voyage comme une date : `"2026-12-03"`. La transmettre comme un instant à minuit (`"2026-12-03T00:00:00Z"`) la décale d'un jour chez tout client situé à l'ouest de Greenwich.

Reste la question que pose la [page suivante](../fuseaux/) : un instant appartient à quel jour ?
