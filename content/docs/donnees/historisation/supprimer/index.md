---
title: "I.6.2 Supprimer, logiquement ou physiquement"
weight: 2
---

# I.6.2 Supprimer, logiquement ou physiquement

Supprimer une fiche peut vouloir dire deux choses très différentes.

- **La suppression logique** (*soft delete*) marque la ligne comme supprimée, ici en remplissant `supprime`. La donnée reste en base, on sait qui l'a supprimée, et on peut la restaurer.
- **La suppression physique** efface vraiment la ligne. Rien ne se restaure, et c'est parfois exactement ce qu'on veut.

## La suppression logique

Plutôt que de compter sur chaque développeur pour écrire `UPDATE … SET supprime = …`, un déclencheur transforme tout `DELETE` en suppression logique :

```sql
CREATE FUNCTION supprimer_logiquement() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF current_setting('app.suppression_physique', true) = 'on' THEN
    RETURN OLD;                                   -- suppression physique autorisée
  END IF;
  UPDATE client SET supprime = '{}' WHERE id = OLD.id AND supprime IS NULL;
  RETURN NULL;                                    -- annule le DELETE
END $$;

CREATE TRIGGER client_supprimer BEFORE DELETE ON client
  FOR EACH ROW EXECUTE FUNCTION supprimer_logiquement();
```

Le `'{}'` écrit dans `supprime` est aussitôt remplacé par une vraie trace par le déclencheur `tracer()` de la [page précédente](../tracer/). La démonstration :

```text
=== 3. Alice supprime la fiche à 11 h : le DELETE devient une suppression logique
         email         |                      supprime
-----------------------+-----------------------------------------------------
 ana.durand@exemple.fr | {"le": "2026-11-29T11:00:00+01:00", "par": "alice"}

 clients_actifs
----------------
              0
```

### Ce qu'elle coûte

La suppression logique déplace le problème : la ligne est toujours là, et **toute la base doit faire comme si elle n'y était pas**.

- **Chaque lecture doit filtrer** `WHERE supprime IS NULL`. Un oubli, et le client supprimé réapparaît dans une liste, un export, un e-mail. On fait lire à l'application une vue plutôt que la table :

  ```sql
  CREATE VIEW client_actif AS
    SELECT id, email, nom, cree, modifie FROM client WHERE supprime IS NULL;
  ```

  Une politique de sécurité ligne à ligne (*row-level security*) va plus loin : elle applique le filtre même aux requêtes écrites directement sur la table.

- **Les contraintes d'unicité deviennent partielles.** Ana revient avec le même e-mail : un index unique ordinaire la refuserait, à cause de sa fiche supprimée. L'unicité ne doit valoir que pour les clients actifs :

  ```sql
  CREATE UNIQUE INDEX client_email_actif ON client (lower(email)) WHERE supprime IS NULL;
  ```

  ```text
  === 4. Ana revient à 11 h 05 avec le même e-mail : accepté, l'ancienne fiche est supprimée
  --- un second client actif avec le même e-mail est refusé
  ERROR:  duplicate key value violates unique constraint "client_email_actif"
           email         |        nom        |          cree_le          | supprime
  -----------------------+-------------------+---------------------------+----------
   ana.durand@exemple.fr | Ana Martin-Durand | 2026-11-29T09:00:00+01:00 | t
   ana.durand@exemple.fr | Ana Durand        | 2026-11-29T11:05:00+01:00 | f
  ```

- **Les clés étrangères ne voient rien.** Les commandes d'un client supprimé logiquement le référencent toujours, et `ON DELETE CASCADE` ne se déclenche pas, puisqu'il n'y a pas de `DELETE`. C'est souvent souhaitable (les commandes passées restent), mais il faut décider, entité par entité, ce que devient ce qui dépend d'une ligne supprimée.

- **La table grossit** de lignes que personne ne lit. Les index les plus utilisés peuvent être partiels (`WHERE supprime IS NULL`) pour ne porter que les lignes actives.

## La suppression physique

Elle se fait par un vrai `DELETE`, que le déclencheur laisse passer seulement sur demande explicite, dans la transaction :

```sql
BEGIN;
SELECT set_config('app.utilisateur', 'dpo', true);
SELECT set_config('app.suppression_physique', 'on', true);
DELETE FROM client WHERE id = $1;
COMMIT;
```

Les clés étrangères s'appliquent alors normalement : `RESTRICT` refuse de supprimer un client qui a des commandes, `CASCADE` les supprime avec lui. Le [chapitre I.1](../../composition-agregation/stockage/) a montré comment choisir entre les deux.

## Le RGPD : effacer, c'est effacer

Le droit à l'effacement (article 17 du RGPD) oblige, sur demande et sauf exception, à effacer les données personnelles d'une personne. **Une suppression logique n'est pas un effacement** : toutes les données sont encore là. Deux réponses sont possibles.

![Ce qui reste après une suppression logique, une suppression physique et une anonymisation, dans la table, dans l'historique et pour l'application](suppressions.svg)

- **La suppression physique**, quand rien n'oblige à garder la ligne.
- **L'anonymisation**, quand une autre obligation impose de garder ce qui en dépend. Les factures, par exemple, doivent être conservées plusieurs années au titre des obligations comptables. On garde alors la ligne du client, mais on remplace ses données personnelles (nom, e-mail, adresse) par des valeurs neutres. Les commandes et les statistiques restent justes ; la personne n'est plus identifiable.

Dans les deux cas, l'effacement doit atteindre **toutes les copies** : l'historique de la [page suivante](../historiser/), les projections et index de recherche du [chapitre I.5](../../normalisation/denormaliser/), les journaux d'application. Les sauvegardes ne se modifient pas ligne à ligne : on documente leur durée de conservation, et une restauration doit réappliquer les effacements faits depuis.

## Que choisir

| Situation | Suppression |
|---|---|
| Une erreur de saisie à annuler, une fiche à restaurer | logique |
| Un objet qui doit rester visible dans l'historique (un produit retiré du catalogue, mais présent dans des commandes passées) | logique, ou simple statut « archivé » |
| Des données sans valeur une fois supprimées (un panier abandonné, un jeton expiré) | physique, par une purge régulière |
| Une demande d'effacement, sans obligation de conservation | physique, historique compris |
| Une demande d'effacement, avec des documents à conserver | anonymisation |
