---
title: "II.4 Faire évoluer une API"
bookCollapseSection: true
weight: 4
---

# Chapitre II.4 — Faire évoluer une API sans casser ses clients

Une API publiée a des clients qu'on ne maîtrise pas : l'application mobile installée sur des milliers de téléphones, le site d'un partenaire, le service d'une autre équipe, ou l'entrepôt qui lit les événements de la boutique. Ils ne se mettent pas à jour en même temps que le serveur. Faire évoluer l'API, c'est donc changer le serveur sans que ces clients s'en aperçoivent, ou en les prévenant longtemps à l'avance.

## Le fil rouge : la réponse d'une commande

L'application mobile de la boutique affiche les commandes à partir de `GET /commandes/{id}` :

```json
{"id": "c42", "statut": "PAYEE", "montant_centimes": 3990, "livraison": "Lyon"}
```

L'équipe veut ajouter la devise, renommer un champ, ajouter un statut « remboursée ». Un programme Go fait lire chaque nouvelle réponse par deux clients écrits pour la version 1 : un client **tolérant**, qui ignore les champs inconnus, et un client **strict**, qui les refuse.

| Changement | Client tolérant | Client strict |
|---|---|---|
| Ajouter un champ | ✅ | ❌ erreur |
| Retirer un champ | ⚠️ valeur vide, **sans erreur** | ⚠️ valeur vide, **sans erreur** |
| Renommer un champ | ⚠️ **0 centime, sans erreur** | ❌ erreur |
| Changer le type d'un champ | ❌ erreur | ❌ erreur |
| Ajouter une valeur à une énumération | ⚠️ « statut inconnu » | ⚠️ « statut inconnu » |
| Changer le sens d'un champ (euros au lieu de centimes) | ⚠️ **39 centimes, sans erreur** | ⚠️ **39 centimes, sans erreur** |

Les erreurs se voient et se corrigent. Les ⚠️ sont pires : le client continue, avec une donnée fausse.

## Plan du chapitre

1. [Ce qui casse un client](compatibilite/) : changement compatible ou non, rétrocompatibilité et compatibilité ascendante, lecteur tolérant.
2. [Changer sans casser](changer/) : élargir puis restreindre, versionner une API HTTP, un message Protobuf, un événement.
3. [Déprécier et retirer](deprecier/) : annoncer, mesurer, retirer, et faire vérifier les contrats par l'intégration continue.
