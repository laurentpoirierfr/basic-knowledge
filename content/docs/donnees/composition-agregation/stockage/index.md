---
title: "I.1.2 Stockage : SQL et document"
weight: 2
aliases:
  - /docs/composition-agregation/stockage/
---

# I.1.2 Stockage : SQL et base document

Une base de données ne connaît ni la composition ni l'agrégation : il faut les traduire. En SQL, on les exprime par des tables, des clés étrangères et des règles de suppression. En base document, on les exprime par l'imbrication et par des références.

![Le même modèle en SQL et en document : en SQL, la table ligne_commande pointe vers commande avec ON DELETE CASCADE ; en document, les lignes sont imbriquées dans la commande et le produit est référencé par son identifiant](stockage.svg)

## En SQL

```sql
CREATE TABLE produit (
  id       uuid PRIMARY KEY,
  libelle  text          NOT NULL,
  prix     numeric(10,2) NOT NULL
);

CREATE TABLE categorie (
  id   uuid PRIMARY KEY,
  nom  text NOT NULL
);

-- Agrégation plusieurs-à-plusieurs : une table de jointure
CREATE TABLE produit_categorie (
  produit_id    uuid REFERENCES produit(id)   ON DELETE CASCADE,
  categorie_id  uuid REFERENCES categorie(id) ON DELETE CASCADE,
  PRIMARY KEY (produit_id, categorie_id)
);

CREATE TABLE commande (
  id         uuid PRIMARY KEY,
  client_id  uuid        NOT NULL REFERENCES client(id),
  passee_le  timestamptz NOT NULL,
  statut     text        NOT NULL,
  -- Objet valeur composé : l'adresse est rangée dans la commande
  liv_rue          text NOT NULL,
  liv_code_postal  text NOT NULL,
  liv_ville        text NOT NULL
);

-- Composition : la ligne vit et meurt avec sa commande
CREATE TABLE ligne_commande (
  commande_id    uuid NOT NULL REFERENCES commande(id) ON DELETE CASCADE,
  numero         int  NOT NULL,
  produit_id     uuid NOT NULL REFERENCES produit(id) ON DELETE RESTRICT,
  quantite       int  NOT NULL CHECK (quantite > 0),
  prix_unitaire  numeric(10,2) NOT NULL,  -- copié au moment de la commande
  PRIMARY KEY (commande_id, numero)
);
```

Chaque relation du modèle devient une construction précise.

- **Composition.** La colonne `commande_id` est obligatoire (`NOT NULL`) et n'accepte qu'une valeur : c'est l'exclusivité. `ON DELETE CASCADE` lie le cycle de vie. La clé primaire `(commande_id, numero)` reprend la clé du parent : c'est l'identité dépendante vue en UML.
- **Objet valeur.** L'adresse devient des colonnes de la table du tout. Si une commande pouvait avoir plusieurs adresses, elles iraient dans une table séparée, elle aussi en cascade.
- **Agrégation.** Le lien plusieurs-à-plusieurs passe par une table de jointure. La cascade ne porte que sur les lignes de liaison : supprimer une catégorie supprime ses liens, pas ses produits.
- **Association ligne → produit.** `ON DELETE RESTRICT` interdit de supprimer un produit déjà commandé. En pratique, on archive le produit (colonne `actif`) plutôt que de le supprimer.

La base fait respecter ces règles quel que soit le code qui l'utilise. En contrepartie, lire une commande complète demande une jointure entre `commande` et `ligne_commande`, et l'écrire demande une transaction qui couvre les deux tables.

## En base document

L'exemple suit la syntaxe de MongoDB, mais le raisonnement vaut pour les autres bases document.

```javascript
// collection commandes
{
  "_id": "c42",
  "clientId": "u7",
  "passeeLe": "2026-11-28T10:15:00Z",
  "statut": "PAYEE",
  "adresseLivraison": {
    "rue": "12 rue des Lilas",
    "codePostal": "69003",
    "ville": "Lyon"
  },
  "lignes": [
    {
      "numero": 1,
      "produitId": "p3",
      "libelle": "Moulin à café",
      "prixUnitaire": 39.90,
      "quantite": 1
    },
    {
      "numero": 2,
      "produitId": "p8",
      "libelle": "Filtres papier",
      "prixUnitaire": 4.50,
      "quantite": 2
    }
  ]
}

// collection produits
{
  "_id": "p3",
  "libelle": "Moulin à café",
  "prix": 42.00,
  "categorieIds": ["cuisine", "promo"]
}
```

- **Composition → imbrication.** Le document est l'unité d'écriture atomique. La commande et ses lignes sont créées, modifiées et supprimées en une seule opération. Le cycle de vie lié et l'exclusivité sont garantis sans rien ajouter.
- **Agrégation et association → référence.** Le produit est désigné par son identifiant. Aucune clé étrangère n'existe : la base ne vérifie pas que `p3` existe, et n'empêche pas sa suppression. Ces règles passent dans le code de l'application.
- **Plusieurs-à-plusieurs → tableau d'identifiants.** On le place du côté qui reste petit : un produit a peu de catégories, alors qu'une catégorie peut avoir des milliers de produits. Un index sur `categorieIds` sert la requête inverse, « les produits de la catégorie ».
- **Copie volontaire.** Le libellé et le prix sont copiés dans la ligne. Le prix du produit vaut 42,00 € aujourd'hui, mais la commande garde 39,90 €. La copie évite aussi une seconde lecture pour afficher la commande.

## Quand une composition ne doit pas être imbriquée

L'imbrication est le choix par défaut pour une composition, mais pas toujours le bon.

- **Croissance sans limite.** MongoDB limite un document à 16 Mo, et chaque lecture rapporte le document entier. Les lignes d'une commande restent peu nombreuses. Les messages d'une conversation, eux, s'accumulent sans fin : ils vont dans une collection séparée qui porte l'identifiant du parent, et la suppression en cascade est à coder.
- **Accès fréquent aux parties seules.** « Toutes les lignes qui contiennent le produit p3 », pour un rappel de produit, reste possible avec un index sur `lignes.produitId`. Mais si ce type de requête devient le cas courant, l'imbrication travaille contre vous.
- **Écritures concurrentes.** Si plusieurs utilisateurs modifient souvent des parties différentes du même tout, le document unique devient un point de contention.

## Synthèse

| | SQL | Document |
|---|---|---|
| Composition | Clé étrangère `NOT NULL`, `ON DELETE CASCADE`, clé primaire composée | Imbrication dans le document du tout |
| Objet valeur | Colonnes dans la table du tout | Sous-document |
| Agrégation plusieurs-à-plusieurs | Table de jointure | Tableau d'identifiants du côté le plus petit |
| Association | Clé étrangère avec `RESTRICT` ou `SET NULL` | Identifiant, intégrité vérifiée par l'application |
| Qui garantit les règles | La base | Le document garantit l'atomicité du tout ; le reste revient au code |

> [!TIP]
> En base document, la frontière d'un document suit celle de la composition. Ce qui vit et meurt ensemble est stocké ensemble.

La page suivante montre comment cette frontière se retrouve [dans les API](../exposition/).
