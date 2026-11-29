---
title: "I.9.3 Étendre puis contracter"
weight: 3
---

# I.9.3 Étendre puis contracter

## Le problème

Remplacer `montant numeric` par `total_centimes int` en une migration (`ALTER COLUMN … TYPE`, puis `RENAME`) réécrit le million de lignes sous verrou exclusif, et casse à l'instant même toutes les instances de l'application qui écrivent encore `montant`. Or un déploiement n'est jamais instantané : pendant quelques minutes, l'ancienne et la nouvelle version de l'application tournent **ensemble**, contre le **même** schéma.

La réponse est celle du [chapitre II.4](../../../echanges/evolution-api/) pour les API, appliquée au schéma : **étendre** (ajouter le nouveau à côté de l'ancien), **migrer** (faire passer l'application et les données), puis **contracter** (retirer l'ancien), en plusieurs déploiements.

![Étendre puis contracter : le schéma passe de la version 4 à la version 7, en ajoutant total_centimes, en rendant montant facultatif, puis en le supprimant, tandis que l'application passe de v1 à v3](etapes.svg)

## Quatre versions du schéma, trois versions de l'application

| Étape | Migration | Application |
|---|---|---|
| Départ | schéma 4 | v1 écrit `montant` |
| Étendre | 0005 : ajouter `total_centimes`, facultative | v2 écrit **les deux** colonnes |
| Rattraper | (programme, par lots) | remplir `total_centimes` des anciennes lignes |
| Transition | 0006 : `montant` devient facultative | v3 n'écrit plus que `total_centimes` |
| Contracter | 0007 : supprimer `montant` | v3 seule |

La démonstration essaie, à chaque version du schéma, l'insertion de chaque version de l'application, dans une transaction annulée :

```text
=== 3. Étendre puis contracter : remplacer montant par total_centimes
quelles versions de l'application peuvent écrire, à chaque version du schéma :
                  | v1 (montant)             | v2 (les deux)            | v3 (total_centimes)
schéma 4          | ok                       | ÉCHEC : colonne absente  | ÉCHEC : colonne absente
schéma 5          | ok                       | ok                       | ÉCHEC : NOT NULL
…
schéma 6          | ok                       | ok                       | ok
schéma 7          | ÉCHEC : colonne absente  | ÉCHEC : colonne absente  | ok
```

Le tableau donne l'**ordre des déploiements** :

- la migration **0005 avant** la v2, sinon la v2 écrit dans une colonne absente ;
- la migration **0006 avant** la v3, sinon la v3 viole le `NOT NULL` de `montant` ;
- la migration **0007 après** l'arrêt de **toutes** les instances v1 et v2.

À chaque migration, toutes les versions encore en service continuent de fonctionner : on peut déployer progressivement, et revenir à la version précédente de l'application si elle pose problème.

## Le rattrapage, et l'instance oubliée

Les lignes existantes n'ont pas de `total_centimes`. On les remplit par un programme, **par lots**, chacun dans sa propre courte transaction : une seule mise à jour du million de lignes tiendrait des verrous de ligne pendant des secondes, gonflerait la table, et ferait prendre du retard aux réplicas ([chapitre III.1](../../../architecture/coherence/)).

```go
for debut := int64(1); debut <= maxID; debut += 100_000 {
	db.Exec(ctx, `UPDATE commande SET total_centimes = round(montant * 100)
		WHERE id BETWEEN $1 AND $2 AND total_centimes IS NULL`, debut, debut+99_999)
}
```

La condition `total_centimes IS NULL` rend le rattrapage **idempotent** : on peut l'interrompre et le relancer sans risque.

```text
à la version 5, la v2 est déployée, puis les anciennes lignes sont rattrapées :
rattrapage : 11 lots de 100 000 lignes, 0 sans total_centimes
une instance oubliée de la v1 écrit encore une commande : 1 ligne sans total_centimes
le rattrapage, idempotent, est relancé une fois la v1 arrêtée : 1 ligne remplie, 0 sans total_centimes
```

Une instance de la v1, oubliée sur un serveur, a écrit une commande **après** le rattrapage, sans `total_centimes`. D'où la règle : le rattrapage se lance une fois **toutes** les instances passées en v2, et se relance pour vérifier qu'il ne reste rien. Une alternative est un déclencheur qui remplit la nouvelle colonne à chaque écriture de l'ancienne, pendant la transition ; il couvre aussi les écritures qu'on ne contrôle pas (scripts, autres services), au prix d'un objet de plus à retirer ensuite.

Une fois le rattrapage terminé, on peut rendre `total_centimes` obligatoire, sans relire la table sous verrou, par la technique de la [page précédente](../verrous/) : une contrainte `CHECK (total_centimes IS NOT NULL) NOT VALID`, sa validation, puis `SET NOT NULL`.

## La démonstration

Le script [`exemples/migrations/demo.sh`](https://github.com/laurentpoirierfr/basic-knowledge/tree/main/exemples/migrations) démarre PostgreSQL 18 et lance le programme Go, qui applique les sept migrations de [`migrations/`](https://github.com/laurentpoirierfr/basic-knowledge/tree/main/exemples/migrations/migrations) par golang-migrate. Les durées varient d'une exécution à l'autre (de 1,9 à 2,1 s pour l'index ordinaire, sur quatre exécutions) ; tout le reste est identique. Sortie complète : [`resultats.txt`](https://github.com/laurentpoirierfr/basic-knowledge/blob/main/exemples/migrations/resultats.txt).

## Ce qu'il faut retenir du chapitre

- **Le schéma se versionne** : des migrations SQL numérotées, embarquées dans le binaire, appliquées par golang-migrate, qui tient `schema_migrations` et s'arrête sur `dirty`.
- **Une migration prend des verrous** : `CREATE INDEX CONCURRENTLY`, des contraintes `NOT VALID` validées à part, et rien qui réécrive une grosse table sous verrou exclusif.
- **`lock_timeout` sur toute migration** : une migration qui attend un verrou fait attendre toute l'application derrière elle. Mieux vaut échouer vite et réessayer.
- **Étendre, migrer, contracter** : jamais de renommage ni de changement de type en une étape ; à chaque migration, toutes les versions de l'application en service doivent fonctionner.
- **Rattraper par lots, de façon idempotente**, une fois toutes les instances à jour, et vérifier qu'il ne reste rien.
