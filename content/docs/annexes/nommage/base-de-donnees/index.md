---
title: "B.1 Bases de données"
weight: 1
---

# B.1 Bases de données

PostgreSQL convertit en minuscules tout identifiant qui n'est pas entre guillemets : `CREATE TABLE LigneCommande` crée la table `lignecommande`. Écrire un nom en majuscules oblige ensuite à le citer partout avec des guillemets (`"LigneCommande"`), et la moindre requête qui les oublie échoue. D'où la règle : **tout en `snake_case`, en minuscules, sans guillemets.** Un identifiant fait au plus 63 octets ; au-delà, PostgreSQL le tronque, avec un simple avertissement (`NOTICE`), et deux noms longs peuvent devenir identiques.

## Les conventions

| Objet | Convention | Exemple | Expression régulière |
|---|---|---|---|
| Table | `snake_case`, au **singulier** | `ligne_commande` | `^[a-z][a-z0-9]*(_[a-z0-9]+)*$`, 63 octets |
| Colonne | `snake_case` | `prix_unitaire` | `^[a-z][a-z0-9]*(_[a-z0-9]+)*$`, 63 octets |
| Clé primaire | `id` | `id` | |
| Clé étrangère | `<table référencée>_id` | `commande_id` | `^[a-z][a-z0-9]*(_[a-z0-9]+)*_id$` |
| Contrainte, index | `<table>_<colonnes>_<suffixe>` | `commande_client_id_fkey` | `^[a-z][a-z0-9]*(_[a-z0-9]+)*_(pkey\|fkey\|key\|idx\|check\|excl\|not_null)$` |
| Migration (golang-migrate) | `<numéro>_<description>.(up\|down).sql` | `000004_ajouter_ean.up.sql` | `^\d{6,}_[a-z][a-z0-9]*(_[a-z0-9]+)*\.(up\|down)\.sql$` |

## Les choix, et leurs raisons

- **Singulier ou pluriel ?** Les deux écoles existent. Le singulier (`commande`) se lit naturellement dans une requête (`commande.passee_le`), correspond au nom de la classe, et évite les pluriels irréguliers. Le pluriel est réservé aux collections d'une API REST ([page B.2](../api-rest/)).
- **`id` pour la clé primaire, `<table>_id` pour la clé étrangère.** Une jointure se lit d'elle-même : `ligne_commande.commande_id = commande.id`.
- **Les suffixes de PostgreSQL pour les contraintes et index.** PostgreSQL nomme lui-même ce qu'on ne nomme pas : `commande_pkey`, `ligne_commande_commande_id_fkey`, `client_email_key` (unicité), `commande_passee_le_idx`, `produit_prix_check`, `creneau_livraison_livreur_id_periode_excl`. Depuis la version 18, les contraintes `NOT NULL` sont aussi nommées : `commande_id_not_null`. Reprendre ces suffixes pour les noms choisis à la main rend tous les noms homogènes, et un message d'erreur (`violates unique constraint "client_email_key"`) dit aussitôt de quoi il s'agit.
- **Une date en `_le`, une durée en unité explicite.** `passee_le`, `cree_le`, `expire_le` pour un `timestamptz` ; `delai_secondes` plutôt que `delai`. En anglais, l'usage est `_at` (`created_at`).
- **Un booléen qui se lit comme une question** : `est_actif`, `a_ete_livre` (`is_active`, `has_shipped`).
- **Pas de préfixe de type** (`tbl_commande`, `str_nom`) ni d'abréviation non décidée : `prix_unitaire`, pas `px_u`.

> [!NOTE]
> Les premiers chapitres de ce livre écrivent `ligne_commande` pour la classe UML `LigneDeCommande`. C'est une **abréviation** (le « de » disparaît), légitime si elle est décidée et écrite : on la note dans le glossaire du projet, et on l'applique partout. La conversion mécanique donnerait `ligne_de_commande` ([page B.5](../verifier/)).

## Exemple

```sql
CREATE TABLE ligne_commande (
  commande_id    uuid    NOT NULL,
  numero         int     NOT NULL,
  produit_id     uuid    NOT NULL,
  quantite       int     NOT NULL,
  prix_unitaire  numeric(10,2) NOT NULL,
  CONSTRAINT ligne_commande_pkey PRIMARY KEY (commande_id, numero),
  CONSTRAINT ligne_commande_commande_id_fkey FOREIGN KEY (commande_id) REFERENCES commande (id) ON DELETE CASCADE,
  CONSTRAINT ligne_commande_quantite_check CHECK (quantite > 0)
);
CREATE INDEX ligne_commande_produit_id_idx ON ligne_commande (produit_id);
```

La [page B.5](../verifier/) donne une requête qui liste les tables, colonnes, index et contraintes d'une base qui s'écartent de ces conventions.
