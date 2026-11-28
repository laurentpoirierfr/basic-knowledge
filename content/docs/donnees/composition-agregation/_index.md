---
title: "I.1 Composition et agrégation"
bookCollapseSection: true
weight: 1
aliases:
  - /docs/composition-agregation/
---

# Chapitre I.1 — Composition et agrégation

Sur un diagramme UML, la composition et l'agrégation se ressemblent : un trait terminé par un losange. Elles disent pourtant des choses très différentes sur la vie des objets. Ces différences se retrouvent jusque dans la base de données et dans les API. Ce chapitre suit un même modèle de la conception jusqu'à l'exposition.

## Le fil rouge : une commande en ligne

Un client passe des commandes. Chaque commande contient une ou plusieurs lignes, une par produit acheté, et une adresse de livraison. Les produits sont rangés dans des catégories.

![Diagramme de classes du modèle : Client, Commande, LigneDeCommande, AdresseDeLivraison, Produit et Catégorie](modele.svg)

| Relation | Nature | Ce qu'elle dit |
|---|---|---|
| Commande ◆ LigneDeCommande | Composition | Une ligne n'existe que dans sa commande. Supprimer la commande supprime ses lignes. |
| Commande ◆ AdresseDeLivraison | Composition d'un objet valeur | L'adresse est copiée dans la commande. Si le client déménage, la commande ne change pas. |
| Catégorie ◇ Produit | Agrégation | Un produit peut être rangé dans plusieurs catégories et survit à leur suppression. |
| LigneDeCommande → Produit | Association | La ligne désigne un produit du catalogue, elle ne le possède pas. |
| Client — Commande | Association | Le client et la commande ont chacun leur propre cycle de vie. |

Deux détails du modèle reviennent dans tout le chapitre.

- **Le prix unitaire est stocké dans la ligne.** Il est copié depuis le produit au moment de la commande. Si le prix du produit change demain, la commande d'hier ne doit pas changer.
- **L'adresse de livraison appartient à la commande.** Ce n'est pas un lien vers l'adresse du client, mais une copie, pour la même raison.

Dans les deux cas, une donnée qui vient d'un objet partagé est figée dans le tout. C'est un choix de conception, pas une redondance à corriger.

## Plan du chapitre

1. [En UML](uml/) : ce que disent les deux losanges, et comment choisir entre eux.
2. [Stockage](stockage/) : tables et clés étrangères en SQL, imbrication et références en base document.
3. [Exposition](exposition/) : ressources REST, schéma GraphQL, messages gRPC.
