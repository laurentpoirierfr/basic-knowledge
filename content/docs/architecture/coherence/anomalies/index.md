---
title: "III.1.2 Ce que l'utilisateur voit"
weight: 2
---

# III.1.2 Ce que l'utilisateur voit

La démonstration monte deux conteneurs PostgreSQL 18 : un **primaire**, et un **réplica** créé par `pg_basebackup`, qui suit le journal du primaire en continu. Pour rendre le retard visible et reproductible, le réplica applique chaque transaction avec 2 secondes de retard (`recovery_min_apply_delay = '2s'`). En production, ce retard vaut en général quelques millisecondes ; il grimpe à plusieurs secondes, voire minutes, lors d'une grosse écriture, d'une saturation du réseau ou d'une requête longue sur le réplica.

## Ne pas voir ce qu'on vient d'écrire

Ana paie, puis la page « Mes commandes » lit sur le réplica :

![Ana paie sur le primaire, puis sa page de commandes lit sur le réplica, qui n'a pas encore appliqué le paiement ; avec un jeton LSN, la lecture attend que le réplica ait atteint la position de l'écriture](lire-ses-ecritures.svg)

```text
=== 1. Ana paie, puis la page « Mes commandes » lit sur le réplica
juste après le paiement : commande c1 ABSENTE sur le réplica
elle apparaît après environ 2.0 s
```

Pour Ana, le paiement a échoué : elle a payé, et sa commande n'existe pas. Elle paie une seconde fois, ou appelle le service client. C'est la garantie **« lire ses propres écritures »** qui manque.

## Des lectures qui reculent

Un répartiteur de charge envoie les lectures tantôt au primaire, tantôt au réplica :

```text
=== 2. Un répartiteur alterne entre le primaire et le réplica
lecture 1 sur le primaire : commande c2 visible
lecture 2 sur le réplica  : commande c2 ABSENTE
lecture 3 sur le primaire : commande c2 visible
lecture 4 sur le réplica  : commande c2 ABSENTE
```

La commande apparaît, disparaît, réapparaît à chaque actualisation. C'est la garantie des **lectures monotones** qui manque. Le même effet se produit avec plusieurs réplicas qui n'ont pas le même retard.

## Remède 1 : lire sur le primaire après une écriture

```text
=== 3. Remède : relire sur le primaire après une écriture
juste après le paiement : commande c3 visible sur le primaire
```

La règle la plus simple : **après une écriture, le même client lit sur le primaire**, pendant quelques secondes ou pour la suite de la session. On la met en œuvre avec un cookie ou un champ de session qui retient l'heure de la dernière écriture, et le routage des lectures le consulte. Elle charge un peu plus le primaire, et seulement pour les clients qui viennent d'écrire.

## Remède 2 : attendre la position de l'écriture

Chaque transaction validée occupe une position dans le journal de PostgreSQL : son **LSN** (*log sequence number*). Le réplica sait jusqu'où il a appliqué le journal (`pg_last_wal_replay_lsn()`). D'où un jeton de cohérence :

1. après l'écriture, le serveur lit la position du journal sur le primaire et la renvoie au client ;
2. pour lire, le client présente ce jeton ;
3. le serveur attend que le réplica ait appliqué le journal jusqu'à cette position, puis lit.

```go
// Après le COMMIT, sur le primaire : la position de l'écriture.
primaire.QueryRow(ctx, `SELECT pg_current_wal_lsn()::text`).Scan(&lsn)

// Avant de lire, sur le réplica : attendre d'avoir atteint ce jeton.
replica.QueryRow(ctx, `SELECT pg_last_wal_replay_lsn() >= $1::pg_lsn`, lsn).Scan(&applique)
```

```text
=== 4. Remède : attendre sur le réplica la position de l'écriture (LSN)
le paiement renvoie le jeton LSN 0/3036BC8
le réplica atteint ce LSN après environ 2.0 s : commande c4 visible
```

Le jeton garantit de lire ses propres écritures sans renvoyer toutes les lectures vers le primaire. Il se paie en **attente** : tout le retard du réplica, ici 2 secondes. Il faut donc une limite (attendre au plus 500 ms, puis lire sur le primaire), et le jeton doit voyager avec le client : dans un cookie, un en-tête, ou la réponse de l'écriture. Le LSN dépend de tout ce qui a été écrit avant ; comme la démonstration écrit toujours la même chose, il est le même à chaque exécution.

## Mesurer le retard

Le primaire sait où en est chaque réplica :

```sql
SELECT state, replay_lag FROM pg_stat_replication;
```

```text
=== 5. Mesurer le retard depuis le primaire
pg_stat_replication : état streaming, retard d'application 00:00:02
```

Ce retard se surveille comme une métrique ordinaire, avec une alerte au-delà de ce que l'application tolère. Pour les autres copies, la mesure est du même ordre : l'âge du plus vieux message non traité d'une file ([chapitre II.3](../../../echanges/sync-async/choisir/)), l'heure du dernier rafraîchissement d'une vue matérialisée ([chapitre I.5](../../../donnees/normalisation/mesurer/)).

La [page suivante](../choisir/) dit où accepter ce retard, et où le refuser.
