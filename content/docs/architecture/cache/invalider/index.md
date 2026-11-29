---
title: "III.5.3 Invalider sans se tromper"
weight: 3
---

# III.5.3 Invalider sans se tromper

## La donnée périmée

Le prix du moulin à café change en base. Si rien ne prévient le cache, il sert l'ancien prix jusqu'à l'expiration de l'entrée. La démonstration utilise une horloge simulée, et une durée de vie d'une minute :

```text
=== 2. Une donnée périmée (durée de vie : 1 min)
12:00:00 première lecture                    : 49,90 € (base)
12:00:10 le prix passe à 44,90 € en base, sans toucher au cache
12:00:20 lecture, le cache n'a pas expiré    : 49,90 € (cache)
12:01:01 lecture, l'entrée a expiré (1 min)  : 44,90 € (base)
12:01:05 le prix passe à 39,90 €, et l'écrivain supprime l'entrée
12:01:06 lecture                             : 39,90 € (base)
```

Pendant cinquante secondes, la fiche affiche 49,90 €. Si le panier relit le prix au même cache, Ana paie 49,90 € un produit qui en vaut 44,90 €. D'où deux règles : le prix payé se lit dans la base, au moment de la commande ; et l'écrivain **invalide** l'entrée quand il modifie la donnée.

Invalider, c'est supprimer l'entrée (la prochaine lecture la recharge) ou la remplacer par la nouvelle valeur (écriture au travers). Dans un système à plusieurs services, l'écrivain n'a pas toujours accès au cache des autres : il publie alors un événement `PrixModifie` ([chapitre II.2](../../../echanges/outbox/)), et chaque détenteur d'un cache invalide le sien. Le retard d'invalidation est celui de l'événement.

## La course entre un lecteur et un écrivain

Supprimer l'entrée ne suffit pas toujours. Un lecteur et un écrivain se croisent :

![La course : le lecteur A lit l'ancienne valeur, l'écrivain modifie la base et supprime l'entrée, puis A écrit l'ancienne valeur dans le cache, qui reste périmé](course.svg)

```text
=== 3. La course entre un lecteur et un écrivain
Sans version : l'écrivain supprime l'entrée
  lecteur A : absent du cache, lit la base : 39,90 €, version 3
  écrivain  : prix à 34,90 €, version 4, supprime l'entrée
  lecteur A : écrit ce qu'il a lu dans le cache
  lecture suivante : 39,90 € (cache), version 3 : PÉRIMÉ jusqu'à l'expiration, dans 1 h
```

L'invalidation est passée **avant** que le lecteur remplisse le cache : elle n'a rien supprimé, et la valeur périmée reste installée pour toute la durée de vie. Le cas est rare (il faut que l'écriture tombe entre la lecture de la base et l'écriture du cache), mais à des milliers de lectures par seconde, il arrive.

Le remède : la table `produit` porte une colonne `version`, incrémentée à chaque modification, comme pour le verrouillage optimiste ([chapitre I.4](../../../donnees/verrouillage/optimiste/)). L'écrivain met la nouvelle version dans le cache, et le cache **refuse toute version plus ancienne** que celle qu'il détient :

```go
// EcrireSiPlusRecent refuse une version plus ancienne que celle déjà en cache.
if verifierVersion && el.Value.(entree).p.Version >= p.Version {
	return false
}
```

```text
Avec version : l'écrivain met la nouvelle version en cache
  lecteur A : absent du cache, lit la base : 34,90 €, version 4
  écrivain  : prix à 29,90 €, version 5, l'écrit dans le cache
  lecteur A : tente d'écrire la version 4 : REFUSÉE, le cache a plus récent
  lecture suivante : 29,90 € (cache), version 5
```

Dans Redis ou Valkey, la même comparaison se fait côté serveur, par un script Lua ou une transaction `WATCH`/`MULTI`, pour que la lecture de la version et l'écriture soient indivisibles. Et la durée de vie reste le filet : même si tout échoue, la donnée périmée finit par disparaître.

## La ruée

Une fiche très consultée expire. Dans la milliseconde qui suit, cent requêtes la trouvent absente, et toutes interrogent la base en même temps pour la même ligne. C'est la **ruée** (*cache stampede*, ou *thundering herd*) : sur une requête coûteuse, elle peut faire tomber la base au moment précis où le cache devait la protéger. La démonstration simule une requête de 50 ms :

```text
=== 4. La ruée sur une entrée absente (requête de 50 ms)
sans protection   : 100 lectures simultanées d'une entrée absente → 100 requêtes à la base
avec singleflight : 100 lectures simultanées d'une entrée absente → 1 requête à la base
```

Le paquet [`golang.org/x/sync/singleflight`](https://pkg.go.dev/golang.org/x/sync/singleflight) regroupe les appels simultanés pour une même clé : le premier lit la base, les autres attendent son résultat et le partagent.

```go
v, _, _ := groupe.Do("produit:2", func() (any, error) {
	p := lireBase(2, lenteur)
	c.Ecrire(p)
	return p, nil
})
```

`singleflight` protège une instance du service. Avec dix instances, la base reçoit encore dix requêtes ; pour aller plus loin, on ajoute un verrou court dans le cache partagé, ou l'on **rafraîchit avant l'expiration** les entrées très lues. Une durée de vie légèrement aléatoire (60 s plus ou moins 10 %) évite aussi que des milliers d'entrées chargées en même temps expirent en même temps.

## La démonstration

Le script [`exemples/cache/demo.sh`](https://github.com/laurentpoirierfr/basic-knowledge/tree/main/exemples/cache) démarre PostgreSQL 18, crée 1 000 produits (`schema.sql`, chargé par `//go:embed`), et joue les quatre scénarios. Les durées de la section 1 varient d'une exécution à l'autre ; tout le reste est identique. Sortie complète : [`resultats.txt`](https://github.com/laurentpoirierfr/basic-knowledge/blob/main/exemples/cache/resultats.txt).

## Ce qu'il faut retenir du chapitre

- **Un cache est une copie** : il a un retard, et il faut savoir lequel on accepte, donnée par donnée.
- **Mesurer avant de cacher** : la base garde déjà les pages chaudes en mémoire. Un cache se juge à son taux de succès, et un cache froid ne sert rien.
- **La lecture paresseuse par défaut**, une capacité bornée (LRU), et toujours une **durée de vie** comme filet de sécurité.
- **Invalider à l'écriture**, et protéger la course par un **numéro de version** : le cache refuse une version plus ancienne.
- **Se protéger de la ruée** avec `singleflight`, un rafraîchissement anticipé, des durées de vie dispersées.
- **Ne jamais décider sur un cache** : le prix payé, le stock réservé, les droits se lisent à la source.
