---
title: "I.3.1 Ce qu'est une transaction"
weight: 1
aliases:
  - /docs/transactions/acid/
---

# I.3.1 Ce qu'est une transaction

Une transaction regroupe plusieurs opérations qui doivent réussir ou échouer ensemble. Pour la boutique, payer une commande en est une :

```sql
BEGIN;

INSERT INTO commande (id, client_id, numero, statut)
VALUES ('0193…', '0192…', 'CMD-2026-000042', 'PAYEE');

INSERT INTO ligne_commande (commande_id, numero, produit_id, quantite, prix_unitaire)
VALUES ('0193…', 1, '0191…', 1, 39.90);

-- Décrémente le stock seulement s'il en reste
UPDATE produit SET stock = stock - 1
WHERE id = '0191…' AND stock >= 1;
-- 0 ligne modifiée : rupture de stock, l'application annule tout (ROLLBACK)

INSERT INTO utilisation_promo (client_id, code, commande_id)
VALUES ('0192…', 'BIENVENUE', '0193…');

COMMIT;
```

## Les quatre promesses : ACID

| Lettre | Promesse | Dans la boutique |
|---|---|---|
| **A**tomicité | Tout ou rien. | Si le stock manque, la commande et ses lignes disparaissent aussi. Il n'existe jamais de commande payée sans ses lignes. |
| **C**ohérence | Les règles déclarées sont respectées à la fin de chaque transaction. | Les contraintes `CHECK (stock >= 0)`, `UNIQUE` et les clés étrangères sont vérifiées. Les règles que la base ne connaît pas restent à la charge du code. |
| **I**solation | Les transactions concurrentes ne se gênent pas… dans une certaine mesure. | Deux clients qui achètent en même temps : c'est tout le sujet des pages suivantes. |
| **D**urabilité | Une fois `COMMIT` confirmé, la donnée survit à une panne. | PostgreSQL écrit d'abord dans son journal (WAL) et le force sur disque avant de confirmer. |

Trois de ces promesses sont absolues. **L'isolation est négociable** : chaque base propose plusieurs niveaux, du plus permissif au plus strict, et le niveau par défaut n'est jamais le plus strict. C'est un choix de performance, et ses conséquences sont rarement connues de ceux qui écrivent le code.

> [!NOTE]
> Le « C » d'ACID ne protège que les règles écrites dans la base. « Un code promo par client » n'est garanti que si une contrainte `UNIQUE (client_id, code)` l'exprime. Sinon, c'est une règle applicative, et la [page suivante](../anomalies/) montre comment elle se contourne.

## Sans transaction explicite

Une instruction exécutée hors de `BEGIN … COMMIT` forme sa propre transaction : c'est le mode *autocommit*, celui de la plupart des pilotes. Chaque `INSERT` est validé aussitôt. Payer une commande en quatre instructions autocommit, c'est accepter qu'une panne entre la deuxième et la troisième laisse une commande payée sans décrément de stock.

## Où placer la transaction dans le code

La règle : **une transaction par cas d'utilisation, la plus courte possible**. En Go avec `database/sql` :

```go
func PayerCommande(ctx context.Context, db *sql.DB, cmd Commande) error {
	tx, err := db.BeginTx(ctx, nil) // niveau par défaut de la base
	if err != nil {
		return err
	}
	defer tx.Rollback() // sans effet si Commit a réussi

	if err := insererCommande(ctx, tx, cmd); err != nil {
		return err
	}
	for _, l := range cmd.Lignes {
		res, err := tx.ExecContext(ctx,
			`UPDATE produit SET stock = stock - $1 WHERE id = $2 AND stock >= $1`,
			l.Quantite, l.ProduitID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrRuptureDeStock // le defer annule tout
		}
	}
	return tx.Commit()
}
```

Une transaction ouverte garde ses verrous et une connexion du pool. Trois erreurs reviennent souvent.

- **Appeler un service externe dans la transaction.** Si l'appel à la banque prend dix secondes, les lignes de stock restent verrouillées dix secondes. Et si la transaction échoue après que la banque a débité, la base annule mais la banque, elle, n'annule rien. Ce problème a ses propres solutions : l'idempotence et le pattern outbox, aux [chapitres II.1](../../../echanges/idempotence/) et [II.2](../../../echanges/outbox/).
- **Attendre l'utilisateur dans la transaction.** Une transaction ne doit jamais rester ouverte pendant qu'un humain réfléchit. PostgreSQL signale ces sessions par l'état `idle in transaction`.
- **Lire hors transaction, puis écrire dedans.** La décision repose alors sur une lecture qui n'est protégée par rien. C'est l'origine de la mise à jour perdue, [page suivante](../anomalies/).
