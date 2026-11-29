---
title: "B. Conventions de nommage"
bookCollapseSection: true
weight: 2
---

# Annexe B — Conventions de nommage

Une équipe passe plus de temps à lire des noms qu'à en écrire. Quand chacun nomme à sa façon, on cherche `prixUnitaire` alors que la colonne s'appelle `prix_u`, on écrit `/commande` alors que l'API attend `/commandes`, et une revue de code se perd en débats de style. Une convention écrite une fois, et vérifiée par un programme, règle ces questions pour de bon.

Cette annexe est une **référence** : pour chaque concept (table, colonne, URL, champ JSON, message, variable, métrique, branche…), la convention retenue, un exemple, la source quand il en existe une, et l'expression régulière qui la vérifie. Toutes les expressions sont regroupées dans un paquet Go testé, [`exemples/nommage`](https://github.com/laurentpoirierfr/basic-knowledge/tree/main/exemples/nommage), qui sait aussi convertir un nom d'une convention à l'autre.

## Les cinq écritures

| Écriture | Exemple | Où |
|---|---|---|
| `snake_case` | `ligne_de_commande` | SQL, champs Protobuf, métriques, fichiers Go |
| `kebab-case` | `points-relais` | segments d'URL, noms Kubernetes, branches git |
| `camelCase` | `prixUnitaire` | attributs UML, champs JSON et GraphQL, paramètres |
| `PascalCase` | `LigneDeCommande` | classes, types, messages, événements |
| `SCREAMING_SNAKE_CASE` | `EN_ATTENTE` | valeurs d'énumération, variables d'environnement |

## Deux règles avant toutes les autres

1. **Une langue par périmètre, décidée et écrite.** Ce livre nomme en français pour rester lisible par toute l'équipe. Une API publique, ou un code partagé avec des équipes d'autres pays, se nomme plutôt en anglais. Le mélange (`commande.created_at`) est le pire des choix.
2. **Une convention par périmètre, même quand les standards divergent.** JSON en `camelCase` (Google) ou en `snake_case` (Zalando) : les deux se défendent ; deux styles dans la même API, non.

## Plan de l'annexe

1. [Bases de données](base-de-donnees/) : tables, colonnes, clés, index, contraintes, migrations.
2. [API REST : du modèle UML aux ressources](api-rest/) : classes, attributs, associations et opérations traduits en URL, paramètres et champs.
3. [Formats et messages](formats-messages/) : JSON, XML, en-têtes HTTP, Protobuf, GraphQL, événements et sujets.
4. [Code et outillage](code-outillage/) : Go, variables d'environnement, Kubernetes, images, métriques, versions et git.
5. [Vérifier et convertir](verifier/) : le paquet Go, ses tests, et une requête SQL qui contrôle une base.
