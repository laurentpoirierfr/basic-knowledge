---
title: "I. Données et cohérence"
bookCollapseSection: true
weight: 1
---

# Partie I — Données et cohérence

Comment modéliser les données, les identifier, et les garder justes quand plusieurs utilisateurs les modifient en même temps.

- **I.1** [Composition et agrégation](composition-agregation/) : du modèle UML au stockage SQL ou document, puis aux API REST, GraphQL et gRPC.
- **I.2** [Choisir une clé](choix-cle/) : clé technique ou fonctionnelle, séquence ou UUID, et ce que cela coûte à la lecture et à la recherche.
- **I.3** [Transactions et isolation](transactions/) : ce que garantit vraiment une transaction, les anomalies de concurrence et leurs remèdes.
- **I.4** [Verrouillage optimiste ou pessimiste](verrouillage/) : éviter qu'une modification en écrase une autre entre deux requêtes.
- **I.5** [Normalisation et dénormalisation](normalisation/) : ranger chaque fait à un seul endroit, puis ajouter des copies mesurées.
- **I.6** [Supprimer ou historiser](historisation/) : tracer qui et quand, supprimer sans perdre la trace, effacer quand il le faut.
- **I.7** [Le temps et l'argent](temps-argent/) : un instant n'est pas une date, un jour n'est pas 24 heures, un montant n'est pas un `float`.
- **I.8** [Comment marche un index](index/) : lire un plan, choisir l'ordre des colonnes, et ne garder que les index utiles.
- **I.9** [Migrations sans interruption](migrations/) : versionner le schéma avec golang-migrate, connaître les verrous, étendre puis contracter.
