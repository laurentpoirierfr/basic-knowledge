---
title: "III.5.1 Pourquoi et où"
weight: 1
---

# III.5.1 Pourquoi et où

## Les étages de cache

Une fiche produit peut être mise en cache à plusieurs endroits entre l'utilisateur et la base :

![Les étages de cache, du navigateur à PostgreSQL : navigateur, CDN, mémoire du programme, cache partagé, base ; plus on est près de l'utilisateur, plus c'est rapide et difficile à invalider](etages.svg)

- **Le navigateur** garde une réponse HTTP selon son en-tête `Cache-Control`. Aucun aller-retour, mais aucun moyen de la reprendre avant son expiration.
- **Un CDN ou un proxy** partage les réponses publiques entre utilisateurs, près d'eux. On peut le purger, avec un délai.
- **La mémoire du programme** : une `map` protégée par un verrou, de l'ordre de la dizaine de nanosecondes. Chaque instance du service a la sienne, et elles divergent.
- **Un cache partagé** (Redis, Valkey) : une seule copie pour toutes les instances, au prix d'un aller-retour réseau, une fraction de milliseconde.
- **PostgreSQL lui-même** garde les pages lues en mémoire (`shared_buffers`) : une requête par clé primaire coûte déjà peu. Avant d'ajouter un cache, il faut avoir mesuré que la base est le goulot.

Chaque étage est une copie de plus, avec son retard. Il faut savoir, pour chaque donnée, à quel étage elle est copiée, et combien de temps elle peut y vieillir.

## Le taux de succès

Un cache se juge à son **taux de succès** : la part des lectures servies sans descendre à l'étage d'en dessous. Il dépend de la répartition des lectures. Dans une boutique, quelques produits concentrent l'essentiel des visites : la démonstration tire les lectures selon une **loi de Zipf**, où le produit le plus consulté l'est deux fois plus que le deuxième, trois fois plus que le troisième, et ainsi de suite (à peu près).

```text
=== 1. Taux de succès selon la capacité du cache (LRU)
20000 lectures de fiches produit, 1 000 produits, loi de Zipf (graine fixe)
capacité du cache | succès | requêtes à la base | durée
                0 |   0.0 % |              20000 | environ 1.5s
               10 |  30.3 % |              13938 | environ 1s
              100 |  67.1 % |               6573 | environ 460ms
             1000 |  95.2 % |                950 | environ 70ms
```

Garder les **10 % de produits les plus lus** (100 sur 1 000) évite deux requêtes sur trois. Les durées varient d'une exécution à l'autre (de 1,5 à 1,6 s sans cache, de 70 à 80 ms avec le cache complet, sur trois exécutions) ; les taux de succès et les nombres de requêtes sont identiques.

Avec 1 000 entrées, tout le catalogue tient en cache, et les 950 requêtes restantes sont les **premières** lectures de chaque produit effectivement consulté : un cache froid ne sert rien. Après un redémarrage, ou une purge, tout repasse par la base, d'un coup : il faut que la base le supporte.

## La capacité et l'éviction

Un cache sans limite finit par contenir toute la base, en mémoire, sans jamais rien rendre. On lui donne une **capacité**, et une règle d'**éviction** pour choisir quoi retirer quand il est plein. La plus courante est **LRU** (*least recently used*) : on retire l'entrée lue il y a le plus longtemps. La démonstration l'écrit en une soixantaine de lignes de Go avec `container/list` ; Redis et Valkey la proposent par configuration (`maxmemory-policy allkeys-lru`).

## Ce qui se met en cache, et ce qui ne s'y met pas

- **Oui** : ce qui est lu beaucoup plus souvent qu'écrit, et peut avoir quelques secondes de retard. Fiches produit, catalogue, configuration, résultats de calculs coûteux.
- **Avec précaution** : ce qui dépend de l'utilisateur (son panier, ses droits). La clé du cache doit contenir l'utilisateur, sans quoi Ana voit le panier de Bob.
- **Non** : ce sur quoi une décision se prend ([chapitre III.1](../../coherence/choisir/)). Le stock au moment de payer se lit dans la base, dans la transaction, jamais dans un cache.

La [page suivante](../strategies/) décrit comment le cache se remplit et se met à jour.
