---
title: "I.5.1 Normaliser"
weight: 1
---

# I.5.1 Normaliser

## Une table plate et ses anomalies

Un export de tableur, un premier prototype, une table « pour aller vite » : tout tient sur une ligne par article commandé.

![Une table plate répète l'e-mail du client et la catégorie du produit ; le modèle normalisé range chaque fait dans une seule table](anomalies.svg)

Cette table fonctionne jusqu'au jour où les données bougent. Elle présente trois anomalies classiques.

- **Anomalie de mise à jour.** Ana change d'e-mail. Il faut modifier toutes ses lignes ; si une seule est oubliée, la base contient deux e-mails pour Ana, et rien ne dit lequel est le bon.
- **Anomalie d'insertion.** Le catalogue reçoit un nouveau moulin. Impossible de l'enregistrer tant que personne ne l'a commandé : il n'existe pas de ligne où le mettre.
- **Anomalie de suppression.** On supprime la seule commande de Léo. Son e-mail disparaît avec elle : on a perdu un client en voulant effacer une commande.

Les trois ont la même cause : **un même fait est écrit à plusieurs endroits**, ou deux faits indépendants sont attachés à la même ligne.

## Les formes normales, en pratique

La théorie relationnelle définit des formes normales successives. Les trois premières suffisent au quotidien, et se résument par une formule : chaque colonne dépend **de la clé, de toute la clé, et de rien d'autre que la clé**.

| Forme | Règle | Ce qu'elle corrige dans la boutique |
|---|---|---|
| **1NF** | Une valeur par case, pas de liste ni de groupe répété | Pas de colonne `produits = "moulin, filtres"` : une ligne par article. |
| **2NF** | Chaque colonne dépend de toute la clé | Dans `ligne_commande (commande_id, numero)`, l'e-mail du client ne dépend que de `commande_id` : il part dans `client`, via `commande`. |
| **3NF** | Aucune colonne ne dépend d'une autre colonne non clé | Le nom de la catégorie dépend de `categorie_id`, pas du produit : il part dans `categorie`. |

La forme de Boyce-Codd (BCNF) et les formes suivantes traitent des cas plus rares, avec plusieurs clés candidates qui se chevauchent. Un modèle en troisième forme normale est le bon point de départ pour une application transactionnelle.

> [!NOTE]
> Une colonne `jsonb` ne viole pas forcément la première forme normale. Les caractéristiques d'un produit, lues et écrites d'un bloc, forment une seule valeur du point de vue du modèle ([annexe A](../../../annexes/postgresql/relationnel-document/)). La règle se viole quand on cherche, filtre ou met à jour les éléments un par un.

## Ce qui n'est pas une redondance

Le prix unitaire de la ligne de commande ressemble au prix du produit, mais ce n'est pas le même fait. L'un dit « ce que le client a payé le 28 novembre », l'autre « ce que coûte le produit aujourd'hui ». Le [chapitre I.1](../../composition-agregation/) l'appelle une **copie datée** : elle est normalisée, puisqu'elle dépend de la ligne et de rien d'autre. Il en va de même de l'adresse de livraison copiée dans la commande.

La question à poser devant chaque donnée qui semble répétée : **si la source change, la copie doit-elle changer ?** Si non, c'est un fait distinct, à garder. Si oui, c'est une redondance, et la [page suivante](../denormaliser/) dit comment la gérer.

## Le prix de la normalisation

Un modèle normalisé demande des jointures pour reconstituer l'information. PostgreSQL les exécute très bien tant que les clés étrangères sont indexées et que les requêtes ne parcourent qu'une petite partie des données, ce qui est le cas de l'immense majorité des écrans d'une application.

Les jointures coûtent cher dans un cas précis : quand une requête **agrège beaucoup de lignes**, comme le tableau de bord des ventes. C'est là, et seulement là, qu'on envisage de dénormaliser.
