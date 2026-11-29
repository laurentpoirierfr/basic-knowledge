---
title: "I.5.2 Dénormaliser"
weight: 2
---

# I.5.2 Dénormaliser

Dénormaliser, c'est ajouter une **copie dérivée** d'une information qui existe déjà, pour la lire plus vite. Le modèle normalisé reste la source de vérité ; la copie n'en est qu'une vue rangée autrement.

Trois questions accompagnent toute copie :

1. **Quelle est la source ?** La copie doit pouvoir être reconstruite à partir d'elle, à tout moment.
2. **Qu'est-ce qui la tient à jour ?** Si la réponse est « le code de l'application, aux bons endroits », elle sera fausse un jour.
3. **Avec quel retard ?** Immédiatement, à la prochaine heure, dans quelques secondes : c'est un choix, à écrire noir sur blanc.

PostgreSQL offre quatre mécanismes, du plus frais au plus différé.

![Quatre techniques, de la copie toujours exacte à la copie en retard : colonne générée, déclencheur, vue matérialisée, projection par événements](techniques.svg)

## Colonne générée : dans la même ligne

Quand la valeur se calcule à partir de colonnes de la même ligne, la base la tient à jour seule :

```sql
ALTER TABLE ligne_commande ADD COLUMN total numeric(12,2)
  GENERATED ALWAYS AS (quantite * prix_unitaire) STORED;
```

Elle est exacte à tout instant, ne peut pas être écrite par erreur, et ne coûte presque rien. Elle s'indexe comme une colonne ordinaire. C'est la dénormalisation sans risque, à utiliser sans hésiter.

## Déclencheur : une autre table, dans la même transaction

Pour une valeur qui agrège d'autres lignes (le chiffre d'affaires d'une catégorie par jour), un déclencheur met à jour une table de synthèse à chaque écriture :

```sql
CREATE TABLE ca_jour_categorie (
  jour date NOT NULL, categorie_id int NOT NULL, ca numeric NOT NULL,
  PRIMARY KEY (jour, categorie_id));

CREATE FUNCTION maj_ca_jour_categorie() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  INSERT INTO ca_jour_categorie (jour, categorie_id, ca)
  SELECT co.passee_le::date, p.categorie_id, NEW.quantite * NEW.prix_unitaire
  FROM commande co, produit p
  WHERE co.id = NEW.commande_id AND p.id = NEW.produit_id
  ON CONFLICT (jour, categorie_id) DO UPDATE SET ca = ca_jour_categorie.ca + excluded.ca;
  RETURN NULL;
END $$;

CREATE TRIGGER ligne_commande_ca AFTER INSERT ON ligne_commande
  FOR EACH ROW EXECUTE FUNCTION maj_ca_jour_categorie();
```

La copie est exacte à chaque `COMMIT`, puisqu'elle fait partie de la même transaction. Trois coûts l'accompagnent.

- **Chaque écriture paie.** Dans le banc d'essai, insérer 20 000 lignes prend 3,3 fois plus de temps avec le déclencheur.
- **Une ligne de synthèse devient un point de passage obligé.** Toutes les commandes du jour dans la catégorie « Moulins » modifient la même ligne de `ca_jour_categorie`. Chaque transaction pose un verrou sur cette ligne jusqu'à son `COMMIT` : sous forte charge, les commandes s'attendent les unes les autres, comme au [chapitre I.3](../../transactions/isolation/). On répartit alors le compteur sur plusieurs lignes, à additionner à la lecture.
- **Il faut couvrir toutes les écritures.** Le déclencheur ci-dessus ignore les `UPDATE` et les `DELETE` de lignes de commande. Une annulation de commande doit, elle aussi, mettre la synthèse à jour.

## Vue matérialisée : un résultat recalculé à la demande

Une vue matérialisée enregistre le résultat d'une requête. On la recalcule quand on veut :

```sql
CREATE MATERIALIZED VIEW ca_jour_categorie AS
  SELECT date_trunc('day', co.passee_le) AS jour, p.categorie_id,
         sum(l.quantite * l.prix_unitaire) AS ca
  FROM ligne_commande l
  JOIN commande co ON co.id = l.commande_id
  JOIN produit p   ON p.id = l.produit_id
  GROUP BY 1, 2;

-- Index unique : nécessaire au rafraîchissement sans blocage
CREATE UNIQUE INDEX ON ca_jour_categorie (jour, categorie_id);

-- Toutes les heures, par exemple avec pg_cron
REFRESH MATERIALIZED VIEW CONCURRENTLY ca_jour_categorie;
```

Elle ne coûte rien aux écritures et se déclare en une requête. Mais :

- **elle est en retard** jusqu'au prochain rafraîchissement. Dans le banc d'essai, après 40 000 nouvelles lignes, elle affiche 400 000 € de moins que la réalité ;
- **chaque rafraîchissement recalcule tout**, ici 1,2 seconde pour 1,5 million de lignes, et ce coût grandit avec les données ;
- **`CONCURRENTLY`** laisse les lectures continuer pendant le rafraîchissement, au prix d'un calcul un peu plus long et d'un index unique obligatoire.

Elle convient aux tableaux de bord qui tolèrent un retard connu : « chiffres arrêtés à la dernière heure ».

## Projection : un modèle de lecture alimenté par des événements

Dernière étape : la copie vit hors de la transaction, voire hors de la base. Chaque commande publie un événement par le [pattern outbox](../../../echanges/outbox/), et un consommateur met à jour un modèle de lecture : une table de synthèse dans une autre base, un index de recherche, un cache.

C'est le principe de la séparation commande-requête (CQRS) : le modèle normalisé reçoit les écritures, et des modèles de lecture, chacun taillé pour un écran, sont alimentés par les événements.

- **La copie est en retard** de quelques secondes : c'est la cohérence à terme du [chapitre III.1](../../../architecture/coherence/).
- **Les écritures ne paient presque rien** : seulement l'insertion de l'événement dans la table outbox.
- **La projection se reconstruit** en rejouant les événements depuis le début, ou en la recalculant depuis la source.
- **Le consommateur doit être idempotent**, puisque la livraison est « au moins une fois » ([chapitre II.1](../../../echanges/idempotence/)).

## Comparaison

| | Colonne générée | Déclencheur | Vue matérialisée | Projection |
|---|---|---|---|---|
| Fraîcheur | immédiate | immédiate | au rafraîchissement | quelques secondes |
| Coût à l'écriture | minime | élevé, et contention possible | nul | faible |
| Coût de mise à jour de la copie | aucun | à chaque écriture | recalcul complet | à chaque événement |
| Complexité | aucune | moyenne : couvrir tous les cas | faible | élevée : courtier, consommateur |
| Portée | une ligne | toute la base | toute la base | au-delà de la base |

Avant de choisir, il faut savoir si l'on en a besoin. C'est l'objet de la [page suivante](../mesurer/).
