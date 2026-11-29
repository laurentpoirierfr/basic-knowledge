---
title: "III.2.3 Une saga solide"
weight: 3
---

# III.2.3 Une saga solide

Une saga dure plus longtemps qu'une transaction, traverse le réseau, et peut être interrompue à n'importe quel moment. Quatre règles la rendent solide.

## 1. Enregistrer l'état de la saga

L'orchestrateur enregistre, après chaque pas, l'étape en cours et le statut de la saga. Extrait de [`exemples/saga/schema.sql`](https://github.com/laurentpoirierfr/basic-knowledge/blob/main/exemples/saga/schema.sql), chargé par `//go:embed` :

```sql
CREATE TABLE saga.saga (
  id                text PRIMARY KEY,
  client            text NOT NULL,
  produit           text NOT NULL,
  quantite          int  NOT NULL,
  montant_centimes  int  NOT NULL,
  carte             text NOT NULL,
  adresse           text NOT NULL,
  etape             int  NOT NULL,   -- prochaine étape à faire, ou à compenser
  statut            text NOT NULL    -- EN_COURS, COMPENSATION, TERMINEE, ANNULEE
);
```

Il ne garde rien en mémoire qui ne soit aussi en base : s'il tombe, un autre reprend la saga à partir de cette ligne. Au démarrage, un orchestrateur relance toutes les sagas `EN_COURS` ou `COMPENSATION`.

## 2. Rendre chaque étape idempotente

L'orchestrateur peut tomber **après** qu'une étape a réussi et **avant** d'avoir enregistré sa progression. À la reprise, il refait l'étape. Chaque étape doit donc supporter d'être rejouée, avec une clé d'idempotence ([chapitre II.1](../../../echanges/idempotence/cle/)) : ici, l'identifiant de la saga.

```go
_, err := db.Exec(ctx, `INSERT INTO paiement.operation (cle, commande, type, montant_centimes)
	VALUES ($1, $2, 'DEBIT', $3) ON CONFLICT (cle) DO NOTHING`, s.ID+"/debit", s.ID, s.MontantCentimes)
```

```text
=== 6. L'orchestrateur tombe après le débit, un autre reprend la saga
1. créer la commande : fait
2. réserver le stock : fait
3. débiter la carte : fait
   l'orchestrateur tombe avant d'enregistrer sa progression
état enregistré : étape 3 (débiter la carte), EN_COURS ; reprise
3. débiter la carte : fait
4. réserver la livraison : fait
5. confirmer la commande : fait
saga c5 : TERMINEE
bilan : commande c5 CONFIRMEE · casque disponible 8 · paiement : DEBIT 49,90 €
```

Le débit a été demandé deux fois, et Ana n'est débitée qu'une fois. Sans la clé, elle aurait payé deux casques. Les compensations obéissent à la même règle : rembourser deux fois serait aussi grave que débiter deux fois.

## 3. Ne jamais abandonner une compensation

Une étape refusée (carte refusée, rupture de stock) est un **refus métier** : la saga part en compensation. Une compensation qui échoue est presque toujours une **panne technique** : le service est indisponible, le réseau coupé. Elle n'a pas le droit d'abandonner, sinon le stock reste réservé pour toujours. On réessaie, avec un délai croissant :

```text
=== 7. Une compensation échoue deux fois, puis réussit
1. créer la commande : fait
2. réserver le stock : fait
3. débiter la carte : REFUS, carte refusée
   compenser 2 : libérer le stock, échec (service stock indisponible), essai 1
   compenser 2 : libérer le stock, échec (service stock indisponible), essai 2
   compenser 2 : libérer le stock, fait
   compenser 1 : annuler la commande, fait
saga c6 : ANNULEE
bilan : commande c6 ANNULEE · casque disponible 8 · paiement : aucun
```

Le service stock doit donc accepter toute compensation légitime : une compensation ne peut pas être « refusée ». Si une compensation échoue encore après des heures, la saga passe dans un état qu'un humain surveille : une alerte, une file de sagas bloquées, une procédure.

## 4. Vivre sans isolation

Une saga n'a pas l'isolation d'une transaction ([chapitre I.3](../../../donnees/transactions/isolation/)) : chaque étape est validée et **visible** tout de suite, même si la saga sera compensée plus tard. Il n'y a qu'une souris en stock ; la saga d'Ana la réserve, puis sa carte est refusée :

```text
=== 8. Pas d'isolation : Bob voit le stock réservé par une saga qui sera annulée
souris disponible : 1
1. créer la commande : fait
2. réserver le stock : fait
   pendant ce temps, Bob voit souris disponible 0 et commande :
   | 1. créer la commande : fait
   | 2. réserver le stock : REFUS, rupture de stock
   |    compenser 1 : annuler la commande, fait
   | saga c8 : ANNULEE
3. débiter la carte : REFUS, carte refusée
   compenser 2 : libérer le stock, fait
   compenser 1 : annuler la commande, fait
saga c7 : ANNULEE
bilan : commande c7 ANNULEE · souris disponible 1 · paiement : aucun
bilan : commande c8 ANNULEE · souris disponible 1 · paiement : aucun
```

Bob n'a pas eu la souris, Ana non plus, et elle est de nouveau en stock. Ce n'est pas un bogue de la démonstration : c'est le prix des sagas. Les parades sont métier :

- **Rendre les états intermédiaires explicites** : la souris est « réservée », pas « vendue » ; une commande `EN_ATTENTE` ne compte pas dans le chiffre d'affaires.
- **Réserver avec une expiration** : une réservation non confirmée après quinze minutes se libère d'elle-même.
- **Relire avant de décider** : une étape qui dépend d'une valeur la relit dans sa propre transaction, au lieu de se fier à ce qu'une étape précédente a vu.
- **Ordonner les étapes** pour que les réservations précèdent de peu la confirmation, et que la fenêtre soit courte.

## La démonstration

Le script [`exemples/saga/demo.sh`](https://github.com/laurentpoirierfr/basic-knowledge/tree/main/exemples/saga) démarre PostgreSQL 18 avec les transactions préparées activées, crée un schéma par service, et lance l'orchestrateur Go. Sa sortie ne dépend pas du hasard : elle est identique d'une exécution à l'autre. Sortie complète : [`resultats.txt`](https://github.com/laurentpoirierfr/basic-knowledge/blob/main/exemples/saga/resultats.txt).

## Ce qu'il faut retenir du chapitre

- **Entre services, pas de transaction commune** : la validation à deux phases existe, mais bloque tout le monde quand le coordinateur tombe, et les services externes ne la parlent pas.
- **Une saga enchaîne des transactions locales**, et défait par des **compensations**, dans l'ordre inverse, celles qui ont réussi.
- **Compenser n'est pas annuler** : le débit et le remboursement restent visibles. Une compensation se conçoit avec le métier, et ce qui ne se compense pas se place en dernier.
- **L'orchestration est le choix par défaut** : l'enchaînement est écrit à un seul endroit, et l'état de chaque saga est en base.
- **Une saga solide** enregistre son état, rejoue des étapes idempotentes, ne renonce jamais à une compensation, et assume l'absence d'isolation par des états intermédiaires explicites.
