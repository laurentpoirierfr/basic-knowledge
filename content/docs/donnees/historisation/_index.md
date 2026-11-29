---
title: "I.6 Supprimer ou historiser"
bookCollapseSection: true
weight: 6
---

# Chapitre I.6 — Supprimer ou historiser

Un `UPDATE` écrase l'ancienne valeur, un `DELETE` efface la ligne : par défaut, une base ne garde que le présent. Or les questions arrivent toujours après coup. Qui a modifié cette fiche ? Que contenait-elle hier ? Qui l'a supprimée, et peut-on la rendre ? Et à l'inverse, quand un client exerce son droit à l'effacement, est-on sûr qu'il ne reste rien de lui ?

Ce chapitre construit, sur PostgreSQL, trois mécanismes simples et complémentaires : une **trace** sur chaque ligne (qui, quand), la **suppression logique ou physique**, et une **table d'historique** qui garde chaque version.

## Le fil rouge : la fiche d'Ana

Le back-office de la boutique gère les fiches clients. Une matinée ordinaire :

| Heure | Qui | Ce qui se passe |
|---|---|---|
| 9 h | Alice | crée la fiche d'Ana Martin, `ana@exemple.fr` |
| 9 h 30 | Bob | corrige le nom : Ana Martin-Durand |
| 10 h 15 | Bob | change l'e-mail : `ana.durand@exemple.fr` |
| 11 h | Alice | supprime la fiche |
| 11 h 05 | Alice | Ana revient : nouvelle fiche, même e-mail |
| 12 h | le délégué à la protection des données | Ana demande l'effacement de son ancienne fiche |

La démonstration rejoue cette matinée sur PostgreSQL 18. Ce qu'elle montre :

| Question | Réponse de la base |
|---|---|
| Qui a modifié la fiche en dernier, et quand ? | `{"par": "bob", "le": "2026-11-29T10:15:00+01:00"}` |
| Une écriture sans utilisateur déclaré ? | refusée : `app.utilisateur non défini` |
| Que devient un `DELETE` ? | une suppression logique, tracée |
| Peut-on recréer un client avec le même e-mail ? | oui ; un second client **actif** avec cet e-mail est refusé |
| Que contenait la fiche à 10 h ? | la version de 9 h 30, retrouvée dans l'historique |
| Que reste-t-il d'Ana après l'effacement ? | qui a fait quoi et quand ; plus aucune donnée personnelle |

## Plan du chapitre

1. [Tracer qui et quand](tracer/) : trois colonnes `jsonb` remplies par un déclencheur, et l'identité transmise par l'application.
2. [Supprimer, logiquement ou physiquement](supprimer/) : les pièges de la suppression logique, l'effacement et l'anonymisation exigés par le RGPD.
3. [Historiser](historiser/) : une table d'historique, l'état d'une fiche à une date donnée, et que choisir.
