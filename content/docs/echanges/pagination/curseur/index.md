---
title: "II.7.2 La pagination par curseur"
weight: 2
---

# II.7.2 La pagination par curseur

## Reprendre après la dernière ligne vue

Au lieu de compter les lignes à sauter, on dit **où reprendre** : après la dernière ligne de la page précédente. C'est la pagination **par curseur** (ou *keyset pagination*) :

```sql
SELECT id, cree_le FROM commande
WHERE (cree_le, id) < ($1, $2)          -- la dernière ligne vue
ORDER BY cree_le DESC, id DESC
LIMIT 20;
```

La comparaison de couples `(cree_le, id) < ($1, $2)` se lit « plus ancienne, ou de même date et d'identifiant plus petit ». PostgreSQL la sert directement avec l'index `(cree_le DESC, id DESC)` : il descend dans l'arbre jusqu'à la position du curseur ([chapitre I.8](../../../donnees/index/)), puis lit 20 entrées. Quelle que soit la profondeur : 20 lignes lues, moins d'une milliseconde, à la page 1 comme à la page 50 000 ([page précédente](../decalage/)).

Et puisque le curseur désigne une **ligne**, et non une position, les commandes qui arrivent ou disparaissent ailleurs ne décalent rien : pas de doublon, pas de ligne sautée.

## Un tri stable

Le curseur n'a de sens que si l'ordre est **total** : deux lignes ne doivent jamais être à égalité. Trier par date seule ne suffit pas : des commandes importées par lots partagent la même date. La démonstration crée 50 commandes, trois par minute, et les parcourt par pages de 20 :

```text
=== 4. Un tri sans départage
50 commandes importées par lots : trois commandes par minute, même cree_le
curseur sur cree_le seul       : 48 commandes parcourues
curseur sur (cree_le, id)      : 50 commandes parcourues
```

Avec un curseur sur `cree_le` seul, la condition `cree_le < dernière date vue` saute les autres commandes de la même minute quand une page se termine au milieu d'un lot : deux commandes perdues, sans erreur. La règle : **toujours terminer le tri par une colonne unique**, en général la clé primaire, et mettre les mêmes colonnes dans le curseur et dans l'index. Une clé UUID v7, ordonnée dans le temps ([chapitre I.2](../../../donnees/choix-cle/)), peut même servir de tri et de curseur à elle seule.

## Un jeton opaque

Le client ne doit pas construire le curseur lui-même : l'API lui rend un **jeton** à renvoyer tel quel pour obtenir la suite. La démonstration encode la dernière ligne vue en JSON, puis en base64 :

```text
=== 6. Une API qui pagine par jeton
GET /commandes?client=client-42&limite=50
  → 50 commandes, "suivant": "eyJjIjoiMjAyNi0wOS0xOFQxMDoyMTowMFoiLCJpIjo3NTAwNDJ9"
  le jeton décodé : {"c":"2026-09-18T10:21:00Z","i":750042}
```

Le jeton est **opaque** pour le client : il ne doit pas en dépendre, et l'API peut en changer le contenu (ajouter une colonne de tri, une version) sans casser personne ([chapitre II.4](../../evolution-api/)). Opaque ne veut pas dire secret : il se décode en une ligne. S'il ne doit pas être modifié ou lu, on le signe, ou on le chiffre. Un jeton illisible est une erreur du client, qui reçoit un `400` ([chapitre II.5](../../erreurs-api/)).

## Ce qu'on perd

- **Sauter à la page 37** : le curseur ne sait que « la suite » (et, avec la condition inverse, « la page précédente »). Pour un écran, on propose plutôt des filtres : une date, un client, un statut.
- **Le nombre total de pages** : il reste aussi coûteux qu'avant, et souvent inutile ; « il y a une suite » suffit, et s'obtient en lisant une ligne de plus que la page ([page suivante](../filtres/)).

C'est le modèle des fils d'actualité, de l'API de Stripe (`starting_after`), de l'API GraphQL de GitHub, et des exports : tout ce qui se parcourt du début à la fin.

La [page suivante](../filtres/) ajoute les filtres, et l'index qu'ils demandent.
