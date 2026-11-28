---
title: "I.1.1 En UML"
weight: 1
aliases:
  - /docs/composition-agregation/uml/
---

# I.1.1 Composition et agrégation en UML

## Trois niveaux de lien

UML distingue trois façons de relier deux classes, de la plus faible à la plus forte.

- **Association** : deux objets se connaissent. Un client passe des commandes, mais aucun des deux n'est une partie de l'autre.
- **Agrégation**, ou *agrégation partagée* : un tout regroupe des parties sans les posséder. Une catégorie regroupe des produits.
- **Composition**, ou *agrégation composite* : un tout possède ses parties. Une commande possède ses lignes.

## La notation

Le losange se place toujours du côté du tout. Il est creux pour l'agrégation et plein pour la composition.

```text
Commande  ◆────────  LigneDeCommande     composition
Catégorie ◇────────  Produit             agrégation
Client    ─────────  Commande            association
```

## Ce qu'impose la composition

La spécification UML 2.5 donne à la composition deux règles précises.

1. **Exclusivité** : une partie appartient à un seul composite à la fois. Une ligne ne peut pas figurer dans deux commandes.
2. **Cycle de vie lié** : quand le composite est supprimé, ses parties sont supprimées avec lui.

La multiplicité du côté du composite vaut donc `1`, ou `0..1` si la partie peut être détachée d'un tout puis rattachée à un autre. Ce second cas est rare.

Une conséquence est moins visible : la partie n'a souvent pas d'identité propre hors de son tout. On parle de « la ligne 2 de la commande c42 », pas de « la ligne 9381 ». Cette identité dépendante réapparaît dans la clé primaire SQL et dans les URL REST.

L'adresse de livraison est un cas particulier de composition : un **objet valeur**. Elle n'a aucune identité, seulement des valeurs (rue, code postal, ville). Deux adresses identiques sont interchangeables, et on la remplace en bloc plutôt que de la modifier.

## Ce que dit, ou ne dit pas, l'agrégation

La spécification est volontairement vague : la sémantique précise de l'agrégation partagée *varie selon le domaine d'application et le modélisateur*. En pratique, elle signale un regroupement. Le tout rassemble des parties qui existent sans lui et qui peuvent appartenir à plusieurs touts.

> [!WARNING]
> Comme l'agrégation n'a pas de règle formelle, deux équipes peuvent la lire différemment. Si le diagramme sert de contrat, précisez en note ce qu'elle implique (suppression, partage), ou remplacez-la par une simple association.

## Les deux relations sur des objets

Un diagramme d'objets montre des instances plutôt que des classes. Il rend la différence visible : la ligne n'a qu'un seul tout, alors que le produit en a deux.

![Diagramme d'objets : la commande c42 compose les lignes l1 et l2 ; le produit moulin est agrégé par les catégories cuisine et promo](objets.svg)

## Quatre questions pour choisir

| Question | Si la réponse est oui |
|---|---|
| La partie peut-elle exister sans le tout ? | Ce n'est pas une composition. |
| La partie peut-elle appartenir à plusieurs touts en même temps ? | Ce n'est pas une composition. |
| Supprimer le tout doit-il supprimer la partie ? | C'est une composition. |
| Le tout est-il toujours créé, lu et modifié avec ses parties ? | C'est probablement une composition. |

Si aucun objet ne joue le rôle de « tout », il s'agit d'une simple association.

## Un piège de vocabulaire : l'agrégat du DDD

En conception pilotée par le domaine (*Domain-Driven Design*), un **agrégat** est un groupe d'objets modifiés ensemble sous le contrôle d'une racine. Seule la racine est accessible de l'extérieur, et elle garantit la cohérence du groupe. La commande et ses lignes forment un agrégat dont la commande est la racine.

L'agrégat du DDD correspond donc à la **composition** UML, pas à l'agrégation : le mot est le même, mais le sens est presque opposé. Entre deux agrégats, on se réfère par identifiant. C'est exactement ce que fait la ligne avec le produit.

La suite du chapitre montre comment ces règles se traduisent [dans le stockage](../stockage/), puis [dans les API](../exposition/).
