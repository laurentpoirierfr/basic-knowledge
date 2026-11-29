---
title: "II.5 Les erreurs d'API"
bookCollapseSection: true
weight: 5
---

# Chapitre II.5 — Les erreurs d'API

Une API passe une bonne partie de sa vie à dire non : la requête est mal formée, la commande n'existe pas, le stock manque, la base ne répond pas. Une erreur bien conçue dit au client **à qui revient la faute**, **s'il peut réessayer**, et **quoi corriger**, sans rien révéler de l'intérieur du serveur. Une erreur mal conçue (un `200` avec `{"ok": false}`, un `500` pour une saisie invalide, une trace de pile renvoyée au navigateur) oblige chaque client à deviner.

## Le fil rouge : sept réponses de l'API des commandes

Une petite API Go répond à sept requêtes, du succès au bogue. Chaque erreur du domaine est traduite, en un seul endroit, en une réponse au format `application/problem+json` (RFC 9457) :

| Cas | Code | Type du problème |
|---|---|---|
| Lire une commande existante | `200 OK` | |
| Créer une commande sans produit, avec une quantité nulle | `422` | `requete-invalide`, avec une erreur par champ |
| Lire une commande inconnue | `404` | `commande-introuvable` |
| Commander 5 articles quand il en reste 2 | `409` | `rupture-de-stock` |
| Modifier une commande avec une version périmée | `412` | `version-perimee` |
| Lire une commande quand la base ne répond pas | `503`, `Retry-After: 5` | `indisponible` |
| Un bogue fait paniquer le gestionnaire | `500` | `about:blank`, sans aucun détail interne |

## Plan du chapitre

1. [Les codes HTTP](codes-http/) : ce que dit chaque famille, à qui revient la faute, et les erreurs classiques.
2. [Le format problem+json](problem-json/) : un type stable pour les programmes, un texte pour les humains, rien d'interne.
3. [Erreur métier ou technique](metier-technique/) : modéliser les erreurs en Go, les traduire une seule fois, les journaliser, et les transposer en gRPC.
