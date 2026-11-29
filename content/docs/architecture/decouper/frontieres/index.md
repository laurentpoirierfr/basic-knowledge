---
title: "III.4.3 Couper sans tout casser"
weight: 3
---

# III.4.3 Couper sans tout casser

Une frontière que rien ne vérifie finit par être franchie : un jour de livraison urgente, quelqu'un écrit la jointure « juste cette fois ». Il faut des frontières que l'outil fait respecter.

## Des frontières dans le code

Dans le code Go, la frontière d'un module est son paquet : seul ce qu'il exporte est son API. Un répertoire `internal/` à l'intérieur du module (`stock/internal/…`) cache ses détails, et le compilateur refuse toute importation venue d'ailleurs. Pour les règles que le compilateur ne voit pas (« `commande` n'importe que `stock/api` »), le test d'architecture du [chapitre III.3](../../hexagonale/choisir/) s'étend sans peine.

## Des frontières dans la base

Dans PostgreSQL, un module = un **schéma** et un **rôle**. Le rôle du module possède ses tables ; les autres rôles n'y ont pas accès, sauf à l'API publique du module, ici une fonction. Extrait de [`exemples/decouper/schema.sql`](https://github.com/laurentpoirierfr/basic-knowledge/blob/main/exemples/decouper/schema.sql), chargé par `//go:embed` :

```sql
CREATE SCHEMA stock    AUTHORIZATION module_stock;
CREATE SCHEMA commande AUTHORIZATION module_commande;

SET ROLE module_stock;
CREATE TABLE stock.article (
  produit     text PRIMARY KEY,
  disponible  int  NOT NULL,
  entrepot    text NOT NULL   -- un détail interne au module stock
);

-- API publique du module stock : ce que les autres ont le droit de savoir.
CREATE FUNCTION stock.disponible(p_produit text) RETURNS int
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = stock
  AS $$ SELECT disponible FROM stock.article WHERE produit = p_produit $$;
REVOKE ALL ON FUNCTION stock.disponible(text) FROM PUBLIC;
RESET ROLE;

-- Le module commande peut appeler l'API du stock, et rien d'autre.
GRANT USAGE ON SCHEMA stock TO module_commande;
GRANT EXECUTE ON FUNCTION stock.disponible(text) TO module_commande;
```

Le module commande se connecte avec son rôle, `module_commande`, et essaie de franchir la frontière :

```text
=== 3. Des frontières de module que PostgreSQL fait respecter
le module commande lit ses propres tables :
  SELECT count(*) FROM commande.ligne
  → 1
il lit directement la table du stock :
  SELECT disponible FROM stock.article WHERE produit = 'casque'
  → REFUS 42501 : permission denied for table article
il joint ses lignes à la table du stock :
  SELECT sum(a.disponible) FROM commande.ligne l JOIN stock.article a USING (produit)
  → REFUS 42501 : permission denied for table article
il modifie le stock :
  UPDATE stock.article SET disponible = 0 RETURNING produit
  → REFUS 42501 : permission denied for table article
il passe par l'API publique du module stock :
  SELECT stock.disponible('casque')
  → 7
```

La fonction `SECURITY DEFINER` s'exécute avec les droits de son propriétaire, le module stock : elle lit la table que l'appelant ne peut pas lire, et ne livre que ce que le module a choisi d'exposer. La colonne `entrepot` reste privée. Le jour où le module stock devient un service, ses appelants appellent déjà une API, et non ses tables : l'extraction ne change que la tuyauterie.

## Extraire progressivement : le figuier étrangleur

Quand un module doit devenir un service, on ne réécrit pas tout d'un coup. Le **figuier étrangleur** (*strangler fig*, Martin Fowler, 2004) pousse autour de l'arbre existant jusqu'à le remplacer :

1. **Mettre une façade** devant le module : un point d'entrée unique (une interface Go, une route HTTP, une fonction SQL) que tous les appelants utilisent déjà.
2. **Construire le nouveau service** derrière la même façade, avec sa propre base, alimentée par une copie des données (événements, [chapitre II.2](../../../echanges/outbox/)).
3. **Basculer le trafic** progressivement : une fonctionnalité, puis une autre, ou un pourcentage de requêtes. Comparer les réponses des deux côtés tant que l'on doute.
4. **Retirer l'ancien code** une fois que plus rien ne l'appelle.

À chaque étape, le système fonctionne et peut revenir en arrière. C'est le contraire de la grande réécriture, qui ne livre rien pendant des mois et rate souvent la date.

## La démonstration

Le script [`exemples/decouper/demo.sh`](https://github.com/laurentpoirierfr/basic-knowledge/tree/main/exemples/decouper) mesure les appels en mémoire et par HTTP, simule 100 000 commandes avec une graine fixe, puis démarre PostgreSQL 18 pour tester les frontières. Les durées de la section 1 dépendent de la machine et varient d'une exécution à l'autre (de 10 à 14 ns, de 72 à 86 µs sur trois exécutions) ; les sections 2 et 3 sont identiques à chaque fois. Sortie complète : [`resultats.txt`](https://github.com/laurentpoirierfr/basic-knowledge/blob/main/exemples/decouper/resultats.txt).

## Ce qu'il faut retenir du chapitre

- **Le problème est l'absence de frontières, pas le nombre de programmes** : le monolithe modulaire donne des frontières sans payer le réseau.
- **Une frontière réseau coûte cher** : des milliers de fois la durée d'un appel de fonction, des pannes qui se multiplient, la transaction et la jointure perdues.
- **On coupe selon le métier**, par contextes délimités : là où le vocabulaire, l'équipe et le rythme de changement changent.
- **Une donnée, un propriétaire** : les autres modules passent par son API ou reçoivent une copie ; entre modules, un identifiant, pas une clé étrangère.
- **Des frontières vérifiées** : un paquet et `internal/` dans le code, un schéma et un rôle dans PostgreSQL. Puis, si un service est justifié, l'extraction progressive par le figuier étrangleur.
