---
title: "II.2.2 La table outbox et son relais"
weight: 2
aliases:
  - /docs/outbox/table-relais/
---

# II.2.2 La table outbox et son relais

L'idée tient en une phrase : **l'événement est écrit dans la base, dans la même transaction que la commande, puis un processus séparé le publie.** La transaction de la commande ne parle qu'à PostgreSQL : elle réussit ou échoue d'un bloc, événement compris.

![L'application écrit la commande et l'événement dans une transaction ; le relais lit les événements en attente avec SKIP LOCKED, les publie sur le courtier, puis les marque publiés ; le consommateur déduplique](outbox.svg)

## La table

Extrait de [`exemples/outbox/schema.sql`](https://github.com/laurentpoirierfr/basic-knowledge/blob/main/exemples/outbox/schema.sql), que le programme de démonstration charge par `//go:embed` :

```sql
CREATE TABLE evenement_sortant (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),  -- ordonné dans le temps (chapitre I.2)
  agregat_id  bigint      NOT NULL,               -- la commande concernée
  type        text        NOT NULL,               -- CommandePayee
  charge      jsonb       NOT NULL,               -- le contenu du message
  cree_le     timestamptz NOT NULL DEFAULT now(),
  publie_le   timestamptz                         -- NULL tant qu'il n'est pas publié
);

-- Index partiel : il ne contient que les événements en attente, et reste minuscule
CREATE INDEX evenement_sortant_en_attente ON evenement_sortant (id) WHERE publie_le IS NULL;
```

L'identifiant de l'événement est un UUID v7 : il donne l'ordre de création, et il servira au consommateur pour dédupliquer.

## Écrire l'événement dans la transaction

```go
err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
	var id int64
	if err := tx.QueryRow(ctx,
		`INSERT INTO commande (montant) VALUES (39.90) RETURNING id`).Scan(&id); err != nil {
		return err
	}
	_, err := tx.Exec(ctx,
		`INSERT INTO evenement_sortant (agregat_id, type, charge)
		 VALUES ($1, 'CommandePayee', jsonb_build_object('commande', $1::bigint))`, id)
	return err
})
```

Si la transaction échoue, ni la commande ni l'événement n'existent. Si elle réussit, les deux existent, et l'événement attendra le temps qu'il faudra : une panne du courtier ne fait plus échouer les paiements, elle retarde seulement les e-mails.

## Le relais

Le relais lit les événements en attente, les publie, puis les marque publiés. Il s'appuie sur `FOR UPDATE SKIP LOCKED`, vu à l'[annexe A](../../../annexes/postgresql/polyvalence/) : plusieurs relais peuvent tourner sans prendre deux fois le même événement.

```go
err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
	rows, err := tx.Query(ctx, `
		SELECT id::text, agregat_id FROM evenement_sortant
		WHERE publie_le IS NULL
		ORDER BY id
		LIMIT 50
		FOR UPDATE SKIP LOCKED`)
	if err != nil {
		return err
	}
	lot, err := pgx.CollectRows(rows, versMessage)
	if err != nil {
		return err
	}
	for _, m := range lot {
		if err := courtier.Publier(m); err != nil {
			continue // reste en attente, sera republié au prochain passage
		}
		if _, err := tx.Exec(ctx,
			`UPDATE evenement_sortant SET publie_le = now() WHERE id = $1::uuid`, m.ID); err != nil {
			return err
		}
	}
	return nil
})
```

### Au moins une fois, jamais zéro

Publier puis marquer laisse une fenêtre : si le relais tombe après la publication mais avant le `COMMIT`, le marquage est annulé, et l'événement sera publié une seconde fois. L'inverse, marquer puis publier, perdrait l'événement en cas de panne. Le relais choisit donc **le doublon plutôt que la perte** : la livraison est « au moins une fois ».

La démonstration le mesure avec le même courtier et les mêmes pannes que la double écriture :

```text
mode              commandes  messages reçus  doublons effets appliqués  perdus
double écriture        1000             955         0              955      45
outbox                 1000            1380       380             1000       0
```

Plus aucune perte. Les 380 doublons, absorbés par le consommateur ([page suivante](../consommateur/)), viennent de deux sources : les accusés de réception perdus par le courtier, et surtout les pannes du relais. Une panne annule le marquage de tout le lot de 50 événements, qui est republié en entier. Des lots plus petits réduisent les doublons au prix de plus de transactions : c'est un réglage, pas une garantie.

> [!NOTE]
> Le programme complet est dans [`exemples/outbox`](https://github.com/laurentpoirierfr/basic-knowledge/tree/main/exemples/outbox). Il se lance avec `./demo.sh`, qui démarre PostgreSQL 18 dans un conteneur. Le tirage aléatoire a une graine fixe : chaque exécution donne les mêmes chiffres.

## L'ordre des événements

Un consommateur reçoit souvent les événements d'une même commande dans l'ordre : `CommandePayee`, puis `CommandeExpediee`. Le relais doit le préserver.

- **Un seul relais** publie dans l'ordre des identifiants. C'est la solution la plus simple, et elle suffit tant que le débit le permet.
- **Plusieurs relais avec `SKIP LOCKED`** se partagent les lots, et peuvent inverser deux événements d'une même commande. Pour garder l'ordre par commande, on répartit les relais par agrégat, par exemple avec `hashtext(agregat_id::text) % 4` pour quatre relais, ou avec des verrous consultatifs (`pg_try_advisory_xact_lock`) par commande.
- **Le courtier doit garder l'ordre lui aussi** : une partition Kafka ou un sujet NATS par clé d'agrégat.

Même ainsi, un doublon peut arriver après un événement plus récent. Un consommateur robuste compare une version, comme on le verra page suivante.

## Réveiller le relais

Un relais qui interroge la table toutes les secondes ajoute jusqu'à une seconde de délai et des requêtes inutiles. `LISTEN` et `NOTIFY` permettent de le réveiller dès qu'un événement est validé :

```sql
-- Dans la transaction de la commande, ou par un déclencheur sur evenement_sortant
NOTIFY evenement_sortant;
```

La notification n'est envoyée qu'au `COMMIT`. Le relais garde tout de même une interrogation périodique, plus espacée, car une notification peut se perdre pendant qu'il redémarre.

## Purger la table

Les événements publiés ne servent plus qu'au diagnostic. On les supprime après quelques jours, par exemple chaque nuit avec pg_cron :

```sql
DELETE FROM evenement_sortant WHERE publie_le < now() - interval '7 days';
```

Pour de gros volumes, on partitionne la table par jour et on supprime les partitions entières, ce qui évite de faire travailler `VACUUM` ([annexe A](../../../annexes/postgresql/limites/)).
