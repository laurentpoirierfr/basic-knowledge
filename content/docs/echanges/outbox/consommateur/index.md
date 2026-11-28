---
title: "II.2.3 Côté consommateur"
weight: 3
aliases:
  - /docs/outbox/consommateur/
---

# II.2.3 Côté consommateur

L'outbox garantit qu'aucun événement n'est perdu, en acceptant qu'un même événement soit publié plusieurs fois. La garantie complète, « chaque effet appliqué exactement une fois », se construit donc des deux côtés : le producteur ne perd rien, le consommateur ne refait rien.

## Dédupliquer dans la transaction de l'effet

Le consommateur enregistre l'identifiant de chaque événement traité, **dans la même transaction que l'effet**. C'est la déduplication du [chapitre II.1](../../idempotence/cle/), avec l'identifiant de l'événement comme clé d'idempotence :

```go
err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
	tag, err := tx.Exec(ctx,
		`INSERT INTO message_traite (message_id) VALUES ($1) ON CONFLICT DO NOTHING`, m.ID)
	if err != nil || tag.RowsAffected() == 0 {
		return err // déjà traité : on ne refait rien
	}
	_, err = tx.Exec(ctx, `INSERT INTO email_confirmation (commande_id) VALUES ($1)`, m.Commande)
	return err
})
// Accuser réception auprès du courtier seulement après le COMMIT
```

Dans la démonstration, le consommateur reçoit 1 380 messages pour 1 000 événements, et applique exactement 1 000 effets.

L'ordre des opérations compte. Le consommateur valide sa transaction, **puis** accuse réception auprès du courtier. S'il tombe entre les deux, le courtier livre de nouveau le message, et la table `message_traite` le reconnaît. Dans l'ordre inverse, un message dont l'accusé est parti mais dont l'effet a échoué serait perdu.

> [!WARNING]
> Un effet hors de la base, comme l'envoi réel d'un e-mail, ne peut pas être dans la même transaction que `message_traite`. Le consommateur applique alors à son tour le pattern outbox : il enregistre « e-mail à envoyer » dans sa transaction, et un relais l'envoie, avec une clé d'idempotence si le prestataire d'e-mail l'accepte. On ne fait que déplacer la frontière, mais on sait exactement où elle est.

## L'ordre et les versions

Même avec un relais ordonné, un doublon de `CommandePayee` peut arriver après `CommandeExpediee`. La déduplication l'écarte, mais d'autres désordres restent possibles entre plusieurs producteurs. Un consommateur qui maintient un état (le statut de la commande dans l'entrepôt) compare une **version** portée par l'événement, et ignore ce qui est plus ancien que ce qu'il connaît :

```sql
UPDATE preparation SET statut = $2, version = $3
WHERE commande_id = $1 AND version < $3;
-- 0 ligne modifiée : événement plus ancien que l'état connu, on l'ignore
```

## Les messages qui échouent toujours

Un événement mal formé, ou qui révèle un bogue du consommateur, échoue à chaque livraison. Sans précaution, il est livré en boucle et bloque ceux qui le suivent. On limite donc le nombre de tentatives, puis on déplace le message dans une **file des messages en échec** (*dead letter queue*), surveillée et traitée à la main. C'est l'application aux messages des règles de rejeu du [chapitre II.1](../../idempotence/rejeu/).

## La capture des changements, alternative au relais

Le relais interroge la table outbox. Une autre approche lit directement le **journal de PostgreSQL** (le WAL) : c'est la capture des changements (*change data capture*, CDC). Chaque `INSERT` dans `evenement_sortant` y apparaît au moment du `COMMIT`, dans l'ordre exact des validations.

| | Relais par interrogation | Capture des changements |
|---|---|---|
| Mise en œuvre | Quelques dizaines de lignes de Go | Un outil de plus (Debezium, ou un client de réplication logique) |
| Délai | Celui de l'interrogation, ou presque nul avec `NOTIFY` | Presque nul |
| Ordre | À organiser (un relais, ou un par agrégat) | Celui des `COMMIT`, garanti |
| Charge sur la base | Requêtes périodiques | Lecture du journal, sans requête |
| Exploitation | Rien de nouveau | Un slot de réplication à surveiller : arrêté, il empêche PostgreSQL de recycler son journal |

On commence en général par le relais, plus simple et suffisant pour la plupart des volumes. La capture des changements se justifie quand le débit ou l'exigence d'ordre augmentent. Dans les deux cas, la table outbox reste la même : seul le moyen de la lire change.

## Ce qu'il faut retenir du chapitre

- **On n'écrit jamais à deux endroits à la fois.** La base et le courtier finissent toujours par diverger.
- **L'événement s'écrit dans la transaction de la commande**, dans une table outbox. Il ne peut plus exister sans elle, ni elle sans lui.
- **Le relais publie au moins une fois.** Il préfère le doublon à la perte.
- **Le consommateur déduplique dans la transaction de son effet**, puis accuse réception.
- **L'ordre se protège par agrégat et par version**, jamais par chance.
