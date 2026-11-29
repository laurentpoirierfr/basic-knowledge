---
title: "III.5.2 Les stratégies"
weight: 2
---

# III.5.2 Les stratégies

Quatre questions définissent un cache : qui le remplit, qui le met à jour, combien de temps une entrée vit, et qui l'invalide.

![Deux stratégies : cache-aside, où l'application lit le cache, puis la base en cas d'absence, et remplit le cache ; écriture au travers, où chaque écriture en base est aussi écrite dans le cache](strategies.svg)

## La lecture paresseuse (cache-aside)

L'application lit d'abord le cache. Si l'entrée est absente, elle lit la base, puis remplit le cache. C'est la stratégie par défaut : simple, et le cache ne contient que ce qui est lu.

```go
func lire(c *Cache, id int) (Produit, string) {
	if p, ok := c.Lire(id); ok {
		return p, "cache"
	}
	p := lireBase(id, 0)
	c.Ecrire(p)
	return p, "base"
}
```

Si le cache tombe, l'application continue à fonctionner : elle lit la base, plus lentement. C'est une qualité essentielle. Un cache dont la panne arrête le service n'est plus un cache, c'est une base de données de plus, à exploiter comme telle.

## La lecture au travers (read-through)

Le cache lit lui-même la base en cas d'absence : l'application ne parle qu'au cache. C'est le même mécanisme que la lecture paresseuse, rangé dans une bibliothèque ou un produit. Le code applicatif est plus simple, mais le cache devient un passage obligé.

## L'écriture au travers (write-through)

À chaque modification, l'application écrit la base, **puis** le cache, avec la nouvelle valeur. Le cache reste à jour sans attendre l'expiration. Avec un numéro de version, c'est aussi le remède à la course entre lecteur et écrivain ([page suivante](../invalider/)). L'ordre compte : la base d'abord, car c'est elle qui fait foi ; si l'écriture du cache échoue, on supprime l'entrée.

## L'écriture différée (write-behind)

L'application n'écrit que dans le cache, qui recopie vers la base plus tard, par lots. Les écritures sont très rapides, mais une panne du cache perd les écritures non recopiées. C'est rarement un bon choix pour des données métier : PostgreSQL sait déjà grouper les écritures, et garantir qu'une transaction validée n'est pas perdue ([chapitre I.3](../../../donnees/transactions/acid/)).

## La durée de vie

Toute entrée reçoit une **durée de vie** (TTL, *time to live*). Elle borne le retard d'une copie, même quand l'invalidation a été oubliée ou a échoué. C'est le filet de sécurité :

- quelques secondes pour un stock affiché ;
- quelques minutes pour une fiche produit ;
- quelques heures pour un référentiel qui change une fois par jour.

Une durée de vie courte coûte des lectures en base ; une longue coûte des données périmées. On la choisit donnée par donnée, avec le métier, comme le retard acceptable du [chapitre III.1](../../coherence/choisir/).

## Le cache HTTP

Pour les réponses d'une API, HTTP a sa propre mécanique, servie par les navigateurs et les CDN :

| En-tête | Effet |
|---|---|
| `Cache-Control: max-age=60` | réutiliser la réponse 60 s sans redemander |
| `Cache-Control: public` | un CDN peut la partager entre utilisateurs |
| `Cache-Control: private` | seul le navigateur de l'utilisateur peut la garder |
| `Cache-Control: no-store` | ne jamais la garder : données personnelles, paiement |
| `ETag: "v3"` | la version de la ressource ([chapitre I.4](../../../donnees/verrouillage/optimiste/)) |
| `If-None-Match: "v3"` | redemander, et recevoir `304 Not Modified` sans corps si rien n'a changé |

L'`ETag` et la réponse `304` revalident sans retransférer : le serveur lit encore la version, mais ne renvoie rien si elle n'a pas changé.

La [page suivante](../invalider/) montre ce qui se passe quand la donnée change.
