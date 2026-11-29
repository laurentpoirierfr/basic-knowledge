---
title: "I.6.1 Tracer qui et quand"
weight: 1
---

# I.6.1 Tracer qui et quand

La traçabilité minimale tient en trois questions par ligne : qui l'a créée, qui l'a modifiée en dernier, qui l'a supprimée, et quand. Elle répond à l'essentiel des demandes du quotidien (« qui a changé l'e-mail d'Ana ? ») pour un coût presque nul.

## Trois colonnes `jsonb`

Chaque événement est une **trace** : un petit document avec l'auteur et l'horodatage.

```sql
CREATE TABLE client (
  id        uuid  PRIMARY KEY DEFAULT uuidv7(),
  email     text  NOT NULL,
  nom       text  NOT NULL,
  cree      jsonb NOT NULL,      -- {"par": "alice", "le": "2026-11-29T09:00:00+01:00"}
  modifie   jsonb,               -- dernière modification
  supprime  jsonb,               -- NULL : client actif
  CONSTRAINT client_traces CHECK (
    est_trace(cree)
    AND (modifie IS NULL OR est_trace(modifie))
    AND (supprime IS NULL OR est_trace(supprime)))
);
```

Les trois mêmes colonnes se retrouvent dans toutes les tables du système : on lit la traçabilité de la même façon partout. La structure peut s'enrichir sans migration, par exemple d'un `"motif"` pour une suppression ou d'un `"via"` pour distinguer le back-office d'un import.

`jsonb` n'impose aucune structure : rien n'empêcherait d'écrire `{"user": 7}` dans une table et `{"par": "7"}` dans une autre. La contrainte `CHECK` vérifie donc la forme de chaque trace :

```sql
CREATE FUNCTION est_trace(t jsonb) RETURNS boolean LANGUAGE sql IMMUTABLE AS $$
  SELECT jsonb_typeof(t) = 'object'
     AND jsonb_typeof(t->'par') = 'string'
     AND coalesce(t->>'le', '') ~ '^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}'
$$;
```

### Et des colonnes ordinaires ?

L'alternative tient en six colonnes : `cree_par`, `cree_le`, `modifie_par`, `modifie_le`, `supprime_par`, `supprime_le`.

| | Trois colonnes `jsonb` | Six colonnes typées |
|---|---|---|
| Lisibilité | une colonne par événement | deux colonnes par événement |
| Évolution | ajouter une clé, sans migration | ajouter une colonne à chaque table |
| Contrôle des types | par une contrainte `CHECK` | par le type des colonnes |
| Clé étrangère vers l'utilisateur | impossible | possible |
| Index sur l'auteur ou la date | sur une expression : `((modifie->>'le'))` | direct |

L'absence de clé étrangère est souvent un avantage : la trace doit survivre à la suppression du compte de l'utilisateur qui l'a écrite. Si l'on interroge souvent la traçabilité (« toutes les fiches modifiées par Bob cette semaine »), des colonnes typées sont plus confortables. Ce livre retient le `jsonb`, plus compact et uniforme.

## La base remplit les traces, pas l'application

Une trace remplie par l'application sera oubliée un jour, dans un script de correction, un import ou une nouvelle fonctionnalité. Un déclencheur la remplit à chaque écriture, sans exception :

![L'application déclare l'utilisateur et modifie la fiche ; le déclencheur tracer() remplit les colonnes cree, modifie et supprime](traces.svg)

```sql
CREATE FUNCTION trace() RETURNS jsonb LANGUAGE sql STABLE AS $$
  SELECT jsonb_build_object('par', utilisateur(), 'le', horloge())
$$;

CREATE FUNCTION tracer() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF TG_OP = 'INSERT' THEN
    NEW.cree := trace();
    NEW.modifie := NULL;
    NEW.supprime := NULL;
  ELSE
    NEW.cree := OLD.cree;                                   -- la création ne change jamais
    IF OLD.supprime IS NULL AND NEW.supprime IS NOT NULL THEN
      NEW.supprime := trace();                              -- suppression logique
    ELSIF OLD.supprime IS NOT NULL AND NEW.supprime IS NULL THEN
      NEW.modifie := trace();                               -- restauration
    ELSE
      NEW.supprime := OLD.supprime;
      NEW.modifie := trace();                               -- modification
    END IF;
  END IF;
  RETURN NEW;
END $$;

CREATE TRIGGER client_tracer BEFORE INSERT OR UPDATE ON client
  FOR EACH ROW EXECUTE FUNCTION tracer();
```

Le déclencheur protège aussi la trace contre les erreurs : une écriture qui tente de modifier `cree` voit sa valeur remplacée par l'ancienne.

> [!NOTE]
> `horloge()` renvoie `now()`, l'heure de début de la transaction. La démonstration lui fait renvoyer des heures fixées (9 h, 9 h 30…), pour que les résultats soient identiques à chaque exécution.

## L'identité vient de l'application

La base ne sait pas qui est connecté au back-office : elle ne voit que le compte technique de l'application. L'application déclare donc l'utilisateur au début de chaque transaction, et la fonction `utilisateur()` refuse toute écriture qui ne l'a pas fait :

```sql
CREATE FUNCTION utilisateur() RETURNS text LANGUAGE plpgsql STABLE AS $$
DECLARE u text := nullif(current_setting('app.utilisateur', true), '');
BEGIN
  IF u IS NULL THEN
    RAISE EXCEPTION 'app.utilisateur non défini : qui fait cette modification ?';
  END IF;
  RETURN u;
END $$;
```

En Go, avec `pgx` :

```go
err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
	// Valable jusqu'à la fin de la transaction seulement (troisième argument : true)
	if _, err := tx.Exec(ctx,
		`SELECT set_config('app.utilisateur', $1, true)`, utilisateurID); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE client SET email = $2 WHERE id = $1`, id, email)
	return err
})
```

Deux détails comptent :

- **`set_config(…, true)` plutôt que `SET LOCAL`** : `SET LOCAL` n'accepte pas de paramètre `$1`, et construire la commande par concaténation ouvrirait une injection SQL.
- **Local à la transaction**, jamais à la session : avec un pool de connexions, un réglage de session resterait attaché à la connexion et serait hérité par la requête suivante, celle d'un autre utilisateur.

## La démonstration

```text
=== 1. Sans utilisateur déclaré, la base refuse d'écrire
ERROR:  app.utilisateur non défini : qui fait cette modification ?

=== 2. Alice crée la fiche à 9 h, Bob la modifie à 9 h 30 puis à 10 h 15
-[ RECORD 1 ]-------------------------------------------------
email    | ana.durand@exemple.fr
nom      | Ana Martin-Durand
cree     | {"le": "2026-11-29T09:00:00+01:00", "par": "alice"}
modifie  | {"le": "2026-11-29T10:15:00+01:00", "par": "bob"}
supprime |
```

La modification de 10 h 15 tentait aussi de réécrire `cree` avec une fausse date : la trace de création est restée celle d'Alice à 9 h. La sortie complète est sur la [page I.6.3](../historiser/), qui contient le script de démonstration.

## La limite de la trace

Ces colonnes ne gardent que **la dernière** modification. Elles disent que Bob a touché la fiche à 10 h 15, mais pas qu'il l'avait déjà fait à 9 h 30, ni ce qu'elle contenait avant. Pour l'historique complet, il faut une table d'historique, objet de la [page I.6.3](../historiser/). Mais avant, la [page suivante](../supprimer/) traite de la troisième colonne : `supprime`.
