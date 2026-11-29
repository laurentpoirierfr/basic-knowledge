---
title: "III.1.3 Que choisir"
weight: 3
---

# III.1.3 Que choisir

La cohérence forte est confortable, mais elle se paie : toutes les lectures sur une seule base, ou des écritures plus lentes, ou un service qui refuse de répondre quand le réseau se coupe. La cohérence à terme passe à l'échelle et résiste aux pannes, mais elle oblige à penser à ce que voit l'utilisateur. Le choix se fait **donnée par donnée, écran par écran**.

## La règle

- **Cohérence forte quand une décision dépend de la valeur.** Vendre le dernier article, accepter un paiement, garantir l'unicité d'un e-mail, appliquer un code promo une seule fois : la décision se prend sur le **primaire**, dans une transaction, avec les remèdes du [chapitre I.3](../../../donnees/transactions/isolation/). Une copie en retard prendrait une mauvaise décision.
- **Cohérence à terme quand un retard ne change aucune décision.** Le catalogue affiché, les statistiques, les recommandations, les résultats de recherche, les e-mails, la comptabilité : quelques secondes de retard ne gênent personne.
- **Lire ses propres écritures pour tout ce que l'utilisateur vient de faire.** C'est la garantie que les utilisateurs remarquent, et la moins chère à offrir.

| Lecture | Cohérence | Comment |
|---|---|---|
| Stock au moment du paiement | forte | primaire, dans la transaction |
| Unicité de l'e-mail à l'inscription | forte | contrainte `UNIQUE` sur le primaire |
| « Mes commandes », juste après un paiement | lire ses propres écritures | primaire après une écriture, ou jeton LSN |
| « Mes commandes », plus tard | à terme | réplica |
| Fiche produit, catalogue | à terme | réplica, cache |
| Recherche de produits | à terme | index de recherche alimenté par des événements |
| Tableau de bord des ventes | à terme, retard affiché | vue matérialisée ([chapitre I.5](../../../donnees/normalisation/)) |

## Rendre le retard supportable

Un retard que l'utilisateur ne comprend pas ressemble à un bogue. Le même retard, expliqué, ne gêne personne :

- **Afficher ce qu'on vient d'écrire** à partir de la réponse de l'écriture, sans relire : l'écran de confirmation affiche la commande renvoyée par `POST /commandes`, pas celle relue sur le réplica.
- **Dire ce qui est en cours** : « Paiement accepté. Votre commande apparaîtra dans votre historique d'ici quelques instants. »
- **Dater les données en retard** : « Chiffres arrêtés à 14 h 00. »
- **Ne jamais faire reculer l'affichage** : une application qui a déjà montré une commande ne la retire pas parce qu'une lecture plus récente tombe sur une copie en retard. Le client garde la version la plus récente qu'il a vue, repérable par une version ou une date de modification ([chapitre I.4](../../../donnees/verrouillage/optimiste/)).

## Mesurer, et fixer une limite

Un retard acceptable est un retard **borné et surveillé**. Pour chaque copie, on écrit ce que l'application tolère, et on le mesure :

| Copie | Mesure | Exemple de limite |
|---|---|---|
| Réplica | `replay_lag` de `pg_stat_replication` | alerte au-delà de 5 s |
| File de messages | âge du plus vieux message non traité | alerte au-delà d'une minute |
| Vue matérialisée | heure du dernier rafraîchissement | alerte au-delà de deux heures |
| Cache | durée de vie des entrées | fixée à la configuration |

Au-delà de la limite, l'application peut se replier : lire sur le primaire, afficher un avertissement, ou retirer un réplica trop en retard de la répartition de charge.

## La démonstration

Le script [`exemples/coherence/demo.sh`](https://github.com/laurentpoirierfr/basic-knowledge/tree/main/exemples/coherence) crée un réseau, un primaire et un réplica PostgreSQL 18, puis lance le programme Go, en une quinzaine de secondes. Le retard du réplica est fixé à 2 s ; les durées mesurées varient de quelques millisecondes d'une exécution à l'autre, et sont arrondies au dixième de seconde. Deux exécutions successives ont donné une sortie identique. Sortie complète : [`resultats.txt`](https://github.com/laurentpoirierfr/basic-knowledge/blob/main/exemples/coherence/resultats.txt).

## Ce qu'il faut retenir du chapitre

- **Toute copie est en retard sur sa source** : réplica, cache, projection, index, autre service. Le retard est rarement nul, et parfois long.
- **Les décisions se prennent sur la source**, dans une transaction : stock, paiement, unicité. Les copies servent l'affichage.
- **Lire ses propres écritures est la garantie que les utilisateurs remarquent** : relire sur le primaire après une écriture, ou attendre un jeton de position dans le journal.
- **Le théorème CAP ne dit pas « choisissez deux sur trois »** : pendant une coupure, on choisit entre répondre et rester cohérent ; le reste du temps, entre latence et cohérence.
- **Un retard accepté se borne, se mesure et s'affiche** : une limite par copie, une alerte, et un écran qui dit ce qui est en cours.
