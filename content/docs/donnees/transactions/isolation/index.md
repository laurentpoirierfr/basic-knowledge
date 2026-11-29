---
title: "I.3.3 Niveaux d'isolation et remèdes"
weight: 3
aliases:
  - /docs/transactions/isolation/
---

# I.3.3 Niveaux d'isolation et remèdes

## Ce que dit la norme

La norme SQL définit quatre niveaux par les anomalies qu'ils interdisent.

| Niveau | Lecture sale | Lecture non répétable | Lecture fantôme |
|---|---|---|---|
| `READ UNCOMMITTED` | possible | possible | possible |
| `READ COMMITTED` | interdite | possible | possible |
| `REPEATABLE READ` | interdite | interdite | possible |
| `SERIALIZABLE` | interdite | interdite | interdite |

Ce tableau ne parle ni de mise à jour perdue ni d'écriture biaisée. Chaque base a donc implémenté les niveaux à sa façon, et le même nom ne donne pas les mêmes garanties partout.

## Ce que fait PostgreSQL

PostgreSQL ne verrouille pas les lectures. Chaque transaction lit un **instantané** de la base, une photographie des données validées à un moment donné : c'est le contrôle de concurrence multiversion (MVCC). Les niveaux diffèrent par le moment où la photographie est prise, et par ce que la base vérifie à l'écriture.

| Niveau | Instantané | Ce que PostgreSQL ajoute |
|---|---|---|
| `READ COMMITTED` (défaut) | Un nouveau à chaque instruction | Rien : une écriture qui attend un verrou relit la ligne à jour, puis continue. |
| `REPEATABLE READ` | Un seul, pris à la première instruction | Si une ligne à modifier a changé depuis l'instantané, erreur `could not serialize access due to concurrent update`. |
| `SERIALIZABLE` | Un seul, comme `REPEATABLE READ` | Il suit aussi les dépendances entre lectures et écritures, et annule une transaction si le résultat ne correspond à aucun ordre en série. |

## La démonstration

Le script [`demo.sh`](demo.sh) lance PostgreSQL 18 dans un conteneur et rejoue chaque scénario à chaque niveau. Deux sessions, A et B, sont pilotées pas à pas par [`demo.sql`](demo.sql), dans l'ordre exact des chronologies de la [page précédente](../anomalies/). Les résultats sont donc identiques à chaque exécution ; la sortie complète est dans [`resultats.txt`](resultats.txt).

| Scénario | `READ COMMITTED` | `REPEATABLE READ` | `SERIALIZABLE` |
|---|---|---|---|
| **1. Dernier article**, stock calculé dans l'application | ❌ 2 ventes, stock 0 | ✅ 1 vente ; B : erreur de sérialisation | ✅ 1 vente ; B : erreur de sérialisation |
| **2. Code promo**, vérifier puis insérer | ❌ code utilisé 2 fois | ❌ code utilisé 2 fois | ✅ 1 fois ; B : erreur de sérialisation |
| **3. Rapport**, deux lectures | ❌ 10 puis 11 commandes | ✅ 10 puis 10 | ✅ 10 puis 10 |

Trois enseignements :

- **Le niveau par défaut de PostgreSQL laisse passer les trois anomalies**, sans la moindre erreur.
- **`REPEATABLE READ` arrête la mise à jour perdue, pas l'écriture biaisée.** Le code promo est utilisé deux fois aussi à ce niveau.
- **Les niveaux stricts ne corrigent rien : ils détectent.** La transaction B échoue avec une erreur de sérialisation (code SQLSTATE `40001`). C'est à l'application de la rejouer.

> [!WARNING]
> Ces résultats valent pour PostgreSQL. MySQL (InnoDB) utilise `REPEATABLE READ` par défaut, mais ses `UPDATE` lisent toujours la dernière version validée : la mise à jour perdue du scénario 1 y passe sans erreur. Oracle appelle `SERIALIZABLE` un isolement par instantané, qui laisse passer l'écriture biaisée du scénario 2. Vérifiez la documentation de votre base avant de compter sur un niveau.

## Les remèdes

Monter le niveau d'isolation n'est qu'un des remèdes, et rarement le premier. La démonstration en teste trois autres.

| Remède | `READ COMMITTED` | `REPEATABLE READ` | `SERIALIZABLE` |
|---|---|---|---|
| **1a. Décrément atomique** | ✅ 1 vente ; B : `UPDATE 0`, rupture détectée | ✅ 1 vente ; B : erreur de sérialisation | ✅ 1 vente ; B : erreur de sérialisation |
| **1b. `SELECT … FOR UPDATE`** | ✅ 1 vente ; B lit le stock 0 après l'attente | ✅ 1 vente ; B : erreur de sérialisation | ✅ 1 vente ; B : erreur de sérialisation |
| **2a. Contrainte `UNIQUE`** | ✅ 1 fois ; B : doublon refusé | ✅ 1 fois ; B : doublon refusé | ✅ 1 fois ; B : erreur de sérialisation |

### Laisser la base faire le calcul

```sql
UPDATE produit SET stock = stock - 1
WHERE id = $1 AND stock >= 1;
```

L'application n'envoie plus une valeur mais une intention. En `READ COMMITTED`, B attend le verrou de A, relit la ligne à jour (stock 0), constate que la condition `stock >= 1` est fausse et ne modifie rien. Le nombre de lignes modifiées, 0, signale la rupture. C'est le remède le plus simple et le plus rapide : à préférer partout où il s'applique.

### Exprimer la règle par une contrainte

```sql
CREATE UNIQUE INDEX utilisation_promo_uq ON utilisation_promo (client_id, code);
```

La règle « une fois par client » devient une contrainte. B attend que A valide, puis son insertion est refusée comme doublon, **quel que soit le niveau d'isolation**. Une contrainte protège aussi contre les imports, les scripts manuels et les autres applications qui écrivent dans la même base. Quand une règle peut s'écrire en contrainte (`UNIQUE`, `CHECK`, clé étrangère, contrainte d'exclusion), c'est la meilleure défense.

### Verrouiller ce qu'on lit

```sql
SELECT stock FROM produit WHERE id = $1 FOR UPDATE;
-- décision dans l'application, puis UPDATE
```

`FOR UPDATE` pose un verrou d'écriture dès la lecture. B attend que A valide, puis lit la valeur à jour. C'est le **verrouillage pessimiste**, utile quand la décision demande une logique que la base ne peut pas exprimer en une instruction. Il a deux coûts : les transactions concurrentes attendent, et deux transactions qui verrouillent les mêmes lignes dans un ordre différent finissent en interblocage (*deadlock*). On verrouille donc toujours dans le même ordre, par exemple par identifiant croissant.

Il ne protège que les lignes qui existent. Pour le code promo, il n'y a aucune ligne à verrouiller avant la première utilisation : `FOR UPDATE` ne sert à rien, et seule la contrainte ou `SERIALIZABLE` fonctionne.

### Passer en `SERIALIZABLE` et rejouer

Quand la règle porte sur plusieurs lignes et ne s'écrit pas en contrainte (« pas plus de trois commandes en attente par client », « au moins un administrateur actif »), `SERIALIZABLE` est le seul remède général. Il impose de rejouer la transaction entière quand elle échoue :

```go
func avecRejeu(ctx context.Context, db *sql.DB, travail func(*sql.Tx) error) error {
	for essai := 1; ; essai++ {
		err := executer(ctx, db, travail)
		var pgErr *pgconn.PgError
		rejouable := errors.As(err, &pgErr) &&
			(pgErr.Code == "40001" || pgErr.Code == "40P01") // sérialisation, interblocage
		if !rejouable || essai == 5 {
			return err
		}
		time.Sleep(time.Duration(essai*essai) * 10 * time.Millisecond)
	}
}

func executer(ctx context.Context, db *sql.DB, travail func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := travail(tx); err != nil {
		return err
	}
	return tx.Commit()
}
```

Rejouer une transaction n'est sans danger que si tout ce qu'elle fait est rejouable. Si elle a déjà prévenu la banque ou envoyé un e-mail, le rejeu le refera. C'est le sujet du chapitre sur l'idempotence.

## Que choisir

| Situation | Remède |
|---|---|
| Modifier un compteur, un stock, un solde | Décrément atomique avec condition, en `READ COMMITTED` |
| Une règle d'unicité, de valeur, de référence | Une contrainte, à tous les niveaux |
| Lire une ligne, décider dans le code, puis l'écrire | `SELECT … FOR UPDATE`, transaction courte |
| Une règle sur plusieurs lignes, impossible en contrainte | `SERIALIZABLE` et rejeu |
| Un rapport ou un export cohérent | `REPEATABLE READ READ ONLY` : un seul instantané pour toutes les lectures |
| Des modifications concurrentes rares, des transactions longues | Verrouillage optimiste avec une colonne `version` ([chapitre I.4](../../verrouillage/optimiste/)) |

## Ce qu'il faut retenir du chapitre

- **Le niveau par défaut laisse passer des anomalies.** En `READ COMMITTED`, deux clients peuvent acheter le dernier article sans qu'aucune erreur ne soit levée.
- **Ne calculez pas dans l'application ce que la base peut calculer.** `stock = stock - 1` plutôt que `stock = 0`.
- **Écrivez les règles en contraintes chaque fois que c'est possible.** Elles tiennent à tous les niveaux et contre tous les clients de la base.
- **Un niveau strict détecte, il ne corrige pas.** Il faut rejouer, donc rendre la transaction rejouable.
- **Un même nom de niveau ne garantit pas la même chose d'une base à l'autre.**
