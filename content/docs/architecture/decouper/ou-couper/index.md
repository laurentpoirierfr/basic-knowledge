---
title: "III.4.2 Où couper"
weight: 2
---

# III.4.2 Où couper

Une frontière mal placée coûte plus cher que pas de frontière du tout : chaque évolution la traverse, et l'on paie la coordination sans en avoir les bénéfices.

## Couper selon le métier, pas selon la technique

Le découpage le plus tentant suit les couches techniques : un « service base de données », un « service API », un « service front ». Il est presque toujours mauvais : ajouter un champ à la commande touche les trois, et chaque évolution métier devient une coordination entre équipes.

On coupe selon le **métier** : catalogue, stock, commande, paiement, livraison. Chaque morceau contient tout ce qu'il faut pour une capacité de l'entreprise, de l'API à la table. Deux mesures guident le tracé :

- **Forte cohésion** : ce qui change ensemble reste ensemble. Le calcul du franco de port et la table des frais de port vivent dans le même module.
- **Faible couplage** : ce qui change pour des raisons différentes est séparé. Le catalogue change quand le marketing refait les fiches ; le stock, quand l'entrepôt change d'organisation.

## Les contextes délimités

Le même mot n'a pas le même sens partout. Pour le catalogue, un produit a un titre et des photos ; pour le stock, une quantité et un emplacement ; pour la livraison, un poids et des dimensions :

![Le produit vu par trois contextes : le catalogue (titre, photos, prix), le stock (quantité, entrepôt), la livraison (poids, dimensions) ; ils ne partagent que l'identifiant](contextes.svg)

C'est la notion de **contexte délimité** (*bounded context*) de la conception pilotée par le domaine (Eric Evans, 2003) : un périmètre à l'intérieur duquel chaque mot a un sens précis et un seul modèle. Une table `produit` unique de quarante colonnes, que trois équipes modifient pour trois raisons, est le signe d'une frontière manquante. Les contextes délimités sont les meilleurs candidats pour des modules.

Indices d'une bonne frontière :

- Le **vocabulaire change** de part et d'autre : « article en stock », « fiche produit », « colis ».
- Une **équipe** différente, ou un **interlocuteur métier** différent, en décide.
- Les deux côtés **changent à des rythmes différents**.
- Ce qui traverse la frontière est **petit** : un identifiant, une quantité, un événement.

## Un seul propriétaire par donnée

Chaque donnée a **un seul module propriétaire**, qui seul l'écrit. Les autres la demandent par son API, ou en reçoivent une copie par des événements ([chapitre II.2](../../../echanges/outbox/)), en acceptant qu'elle soit en retard ([chapitre III.1](../../coherence/)).

- La quantité disponible appartient au **stock**. La commande demande « réserve 2 casques », elle ne fait pas `UPDATE stock.article`.
- Le prix courant appartient au **catalogue**. La commande **copie** le prix au moment de la vente dans sa ligne de commande : c'est une donnée de la commande, figée, que le catalogue n'a pas le droit de changer après coup.
- Entre modules, une référence est un **identifiant**, pas une clé étrangère : la ligne de commande garde `produit text`, sans `REFERENCES stock.article`. La base ne peut plus garantir que le produit existe ; c'est l'API du stock qui le dit au moment de la commande.

Deux modules qui écrivent la même table ne sont pas deux modules : c'est un seul module, découpé en deux par erreur. La [page suivante](../frontieres/) montre comment faire tenir ces règles.
