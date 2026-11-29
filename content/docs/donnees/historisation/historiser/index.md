---
title: "I.6.3 Historiser"
weight: 3
---

# I.6.3 Historiser

La trace de la [page I.6.1](../tracer/) dit qui a modifié une fiche en dernier. Pour savoir **ce qu'elle contenait** à une date donnée, ou pour relire toutes les modifications d'un client contestataire, il faut garder chaque version : c'est le rôle d'une table d'historique.

## Une table d'historique

Une ligne par opération : laquelle, qui, quand, et l'état de la fiche après l'opération.

```sql
CREATE TABLE client_historique (
  id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  client_id  uuid        NOT NULL,
  operation  text        NOT NULL,      -- création, modification, suppression…
  par        text        NOT NULL,
  le         timestamptz NOT NULL,
  donnees    jsonb                       -- état après l'opération ; NULL après un effacement
);
CREATE INDEX client_historique_client_le ON client_historique (client_id, le);
```

Un déclencheur l'alimente après chaque écriture, dans la même transaction : une modification et sa trace dans l'historique sont validées ensemble, ou pas du tout.

```sql
CREATE FUNCTION historiser() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE op text;
BEGIN
  IF TG_OP = 'DELETE' THEN
    -- Suppression physique : on garde qui et quand, pas le contenu.
    INSERT INTO client_historique (client_id, operation, par, le, donnees)
    VALUES (OLD.id, 'suppression physique', utilisateur(), horloge(), NULL);
    RETURN OLD;
  END IF;
  op := CASE
    WHEN TG_OP = 'INSERT' THEN 'création'
    WHEN OLD.supprime IS NULL AND NEW.supprime IS NOT NULL THEN 'suppression logique'
    WHEN OLD.supprime IS NOT NULL AND NEW.supprime IS NULL THEN 'restauration'
    ELSE 'modification' END;
  INSERT INTO client_historique (client_id, operation, par, le, donnees)
  VALUES (NEW.id, op, utilisateur(), horloge(),
          to_jsonb(NEW) - 'id' - 'cree' - 'modifie' - 'supprime');
  RETURN NEW;
END $$;

CREATE TRIGGER client_historiser AFTER INSERT OR UPDATE OR DELETE ON client
  FOR EACH ROW EXECUTE FUNCTION historiser();
```

`to_jsonb(NEW)` capture toute la ligne, quelles que soient ses colonnes : le même déclencheur sert à toutes les tables, et une colonne ajoutée plus tard est historisée sans rien changer.

## La matinée d'Ana, relue

![Chronologie de la fiche d'Ana : création à 9 h, modifications à 9 h 30 et 10 h 15, suppression logique à 11 h, effacement à 12 h ; l'état à 10 h est la version de 9 h 30](chronologie.svg)

```text
=== 5. L'historique de la première fiche, et son état à 10 h
      operation      |  par  | heure |        nom        |         email
---------------------+-------+-------+-------------------+-----------------------
 création            | alice | 09:00 | Ana Martin        | ana@exemple.fr
 modification        | bob   | 09:30 | Ana Martin-Durand | ana@exemple.fr
 modification        | bob   | 10:15 | Ana Martin-Durand | ana.durand@exemple.fr
 suppression logique | alice | 11:00 | Ana Martin-Durand | ana.durand@exemple.fr
```

L'état à une date donnée est la dernière version enregistrée avant elle :

```sql
CREATE FUNCTION client_au(p_id uuid, p_le timestamptz) RETURNS jsonb LANGUAGE sql STABLE AS $$
  SELECT donnees || jsonb_build_object('operation', operation, 'par', par, 'le', le)
  FROM client_historique
  WHERE client_id = p_id AND le <= p_le
  ORDER BY le DESC, id DESC
  LIMIT 1
$$;
```

```text
               etat_a_10h
----------------------------------------
 {                                     +
     "le": "2026-11-29T09:30:00+01:00",+
     "nom": "Ana Martin-Durand",       +
     "par": "bob",                     +
     "email": "ana@exemple.fr",        +
     "operation": "modification"       +
 }
```

## L'effacement atteint l'historique

L'historique est une copie de plus des données personnelles. Un effacement RGPD ([page I.6.2](../supprimer/)) doit donc l'atteindre aussi : on efface le contenu des versions passées, et on garde **qui a fait quoi, et quand**. C'est une *pierre tombale* : la preuve que la fiche a existé et a été effacée, sans rien de ce qu'elle contenait.

```text
=== 6. Effacement RGPD de la première fiche, à 12 h
 fiches_restantes
------------------
                1

      operation       |  par  | heure | donnees
----------------------+-------+-------+---------
 création             | alice | 09:00 |
 modification         | bob   | 09:30 |
 modification         | bob   | 10:15 |
 suppression logique  | alice | 11:00 |
 suppression physique | dpo   | 12:00 |

 mentions_de_ana_martin
------------------------
                      0
```

## La démonstration complète

Le script [`demo.sh`](demo.sh) lance PostgreSQL 18 dans un conteneur et rejoue la matinée d'Ana avec [`demo.sql`](demo.sql), qui contient tout le code de ce chapitre. Sortie complète : [`resultats.txt`](resultats.txt). Les heures sont fixées par la démonstration ; les résultats sont identiques à chaque exécution.

## Les autres façons d'historiser

- **Une table d'audit unique** pour toutes les tables, avec le nom de la table et l'identifiant de la ligne. Moins de tables, mais un seul gros volume, plus difficile à purger table par table.
- **Les tables temporelles** de la norme SQL (*system-versioned tables*), où la base garde elle-même les anciennes versions et répond à `FOR SYSTEM_TIME AS OF`. SQL Server, MariaDB et Db2 les proposent. PostgreSQL ne les a pas en natif ; des extensions s'en approchent. PostgreSQL 18 ajoute en revanche les contraintes temporelles (`WITHOUT OVERLAPS`, `PERIOD`), utiles pour les périodes de validité métier (un tarif valable du 1er au 31 décembre).
- **L'event sourcing**, où l'on ne stocke que les événements (« e-mail changé ») et où l'état courant se recalcule à partir d'eux. L'historique devient la source de vérité ; c'est puissant, mais c'est une autre architecture, avec les projections du [chapitre I.5](../../normalisation/denormaliser/) et les événements du [chapitre II.2](../../../echanges/outbox/).

Une table d'historique a aussi un coût : chaque écriture en fait deux, et le volume grandit sans fin. On la partitionne par mois et on purge au-delà de la durée de conservation décidée, par exemple avec pg_cron ([annexe A](../../../annexes/postgresql/polyvalence/)).

## Que choisir

| Besoin | Mécanisme |
|---|---|
| Savoir qui a créé, modifié en dernier, supprimé | trois colonnes de trace, remplies par déclencheur |
| Pouvoir annuler une suppression | suppression logique, avec vue et index partiels |
| Effacer à la demande d'une personne | suppression physique ou anonymisation, historique compris |
| Retrouver l'état d'une fiche à une date, relire toutes ses modifications | table d'historique alimentée par déclencheur |
| L'historique est le cœur du métier (comptes, stocks, dossiers) | event sourcing |

## Ce qu'il faut retenir du chapitre

- **La base remplit la traçabilité, pas l'application.** Un déclencheur ne l'oublie jamais ; l'application ne fournit que l'identité, avec `set_config(…, true)`.
- **Trois colonnes `jsonb` suffisent pour qui et quand**, à condition qu'une contrainte `CHECK` en vérifie la forme.
- **Une suppression logique ne supprime rien** : il faut filtrer partout, rendre les contraintes d'unicité partielles, et décider du sort de ce qui en dépend.
- **Effacer, c'est effacer partout** : la ligne, l'historique, les copies. Quand des documents doivent être conservés, on anonymise.
- **Pour savoir ce qu'une fiche contenait, il faut une table d'historique**, dans la même transaction que l'écriture, purgée selon une durée décidée.
