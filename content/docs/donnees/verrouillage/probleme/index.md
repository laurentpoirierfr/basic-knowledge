---
title: "I.4.1 La mise à jour perdue entre deux requêtes"
weight: 1
aliases:
  - /docs/verrouillage/probleme/
---

# I.4.1 La mise à jour perdue entre deux requêtes

## Le scénario

Alice ouvre la fiche du moulin à 10:00. Bob l'ouvre à 10:01, corrige la description, et enregistre à 10:03. Alice, qui avait la fiche ouverte depuis 10:00, baisse le prix et enregistre à 10:05.

![Chronologie : Alice et Bob lisent la fiche ; Bob enregistre une description longue ; Alice enregistre son prix avec l'ancienne description, qui efface celle de Bob](requetes.svg)

Le formulaire d'Alice contient toute la fiche telle qu'elle était à 10:00, y compris l'ancienne description. Son enregistrement remplace tout, et la correction de Bob disparaît. Personne n'a reçu d'erreur, et personne ne s'en rendra compte avant qu'un client ne signale la description fausse.

La démonstration le reproduit :

```text
1. Sans contrôle
  alice  ouvre la fiche                                 → 200 OK
  bob    ouvre la fiche                                 → 200 OK
  bob    corrige la description et enregistre           → 204 No Content
  alice  baisse le prix et enregistre                   → 204 No Content
  → fiche finale (ETag "v3") : prix 34.90 €, description « Meules coniques en céramique. »
```

C'est la mise à jour perdue du [chapitre I.3](../../transactions/anomalies/), mais à une autre échelle de temps.

## Pourquoi les remèdes du chapitre I.3 ne s'appliquent pas

Au chapitre I.3, la lecture et l'écriture se trouvaient dans la même transaction, à quelques millisecondes d'écart. Ici, elles sont dans deux requêtes HTTP séparées de cinq minutes.

- **Le niveau d'isolation n'y peut rien.** Chaque requête a sa propre transaction, courte et correcte. `SERIALIZABLE` ne voit aucun conflit entre la transaction de 10:00, terminée depuis longtemps, et celle de 10:05.
- **`SELECT … FOR UPDATE` ne peut pas durer cinq minutes.** Il faudrait garder la transaction et sa connexion ouvertes pendant qu'Alice réfléchit, ce que le [chapitre I.3](../../transactions/acid/) interdit : les autres écritures attendraient, et le pool de connexions s'épuiserait. Et si Alice ferme son navigateur, la transaction ne se termine jamais.
- **Le décrément atomique ne s'applique pas.** Il n'y a pas de calcul à confier à la base : Alice a choisi une nouvelle valeur.

Il faut donc un mécanisme qui survive entre deux requêtes, porté par la donnée elle-même.

## Réduire le risque, sans le supprimer

Deux pratiques réduisent les conflits, sans les éliminer.

- **N'envoyer que ce qui change.** Si Alice n'envoie que le prix (`PATCH` avec `{"prix": 34.90}`), la description de Bob survit. Mais deux personnes qui modifient le même champ se marchent toujours dessus, et un champ dépendant d'un autre (un prix et sa remise) peut devenir incohérent.
- **Découper les fiches.** Une fiche très large, éditée par plusieurs équipes, gagne à être séparée : le prix d'un côté, les textes de l'autre.

La [page suivante](../optimiste/) montre comment détecter le conflit à coup sûr.
