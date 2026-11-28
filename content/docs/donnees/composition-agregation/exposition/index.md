---
title: "I.1.3 Exposition : REST, GraphQL, gRPC"
weight: 3
aliases:
  - /docs/composition-agregation/exposition/
---

# I.1.3 Exposition : REST, GraphQL et gRPC

Une API présente le modèle à des clients qui ne voient ni les tables ni les documents. Une question domine : qu'est-ce qui voyage dans la même réponse, et qu'est-ce qui demande une étape de plus ? La composition et l'agrégation y répondent par défaut. Les parties composées voyagent avec leur tout, et les objets partagés sont désignés par référence.

![Lecture de la commande c42 : dans les trois styles, l'adresse et les lignes arrivent avec la commande ; le produit demande une seconde requête en REST, un resolver en GraphQL et un second appel en gRPC](exposition.svg)

## REST

| Méthode | Route | Effet |
|---|---|---|
| `GET` | `/commandes/{id}` | La commande, avec ses lignes et son adresse |
| `POST` | `/commandes` | Crée la commande et ses lignes en une fois |
| `DELETE` | `/commandes/{id}` | Supprime aussi les lignes |
| `GET` | `/commandes/{id}/lignes/{numero}` | Une ligne, sous-ressource de sa commande |
| `GET` | `/produits/{id}` | URL canonique du produit |
| `GET` | `/categories/{id}/produits` | Les produits d'une catégorie |
| `PUT` | `/categories/{id}/produits/{produitId}` | Range un produit dans la catégorie |
| `DELETE` | `/categories/{id}/produits/{produitId}` | Retire le lien, pas le produit |

Réponse à `GET /commandes/c42` :

```json
{
  "id": "c42",
  "client": { "id": "u7", "href": "/clients/u7" },
  "statut": "PAYEE",
  "adresseLivraison": {
    "rue": "12 rue des Lilas",
    "codePostal": "69003",
    "ville": "Lyon"
  },
  "lignes": [
    {
      "numero": 1,
      "quantite": 1,
      "prixUnitaire": "39.90",
      "produit": {
        "id": "p3",
        "href": "/produits/p3",
        "libelle": "Moulin à café"
      }
    }
  ]
}
```

- **Composition.** Les parties figurent dans la représentation du tout. Leur URL, quand elles en ont une, est imbriquée sous celle du tout, car leur identité en dépend. On crée la commande et ses lignes par un seul `POST`, et un `DELETE` du tout emporte les parties.
- **Agrégation et association.** Le produit est une ressource indépendante, avec son URL propre. La commande n'en donne qu'un lien et quelques champs utiles à l'affichage. Pour obtenir le reste, le client fait une seconde requête, ou utilise un paramètre comme `?expand=produit`, qui reste une convention propre à chaque API.
- **Suppression.** Retirer un produit d'une catégorie supprime le lien, pas le produit. Supprimer un produit déjà commandé répond `409 Conflict`, en cohérence avec le `RESTRICT` de la base, ou bien l'API archive le produit.

> [!WARNING]
> Une URL imbriquée suggère une appartenance. `/categories/cuisine/produits/p3` fonctionne pour gérer le lien, mais le produit doit garder une seule URL canonique, `/produits/p3`, puisqu'il ne dépend d'aucune catégorie.

## GraphQL

```graphql
scalar Decimal

type Commande {
  id: ID!
  statut: StatutCommande!
  client: Client!
  adresseLivraison: Adresse!
  lignes: [LigneDeCommande!]!
}

type LigneDeCommande {
  numero: Int!
  quantite: Int!
  prixUnitaire: Decimal!
  produit: Produit!
}

type Adresse {
  rue: String!
  codePostal: String!
  ville: String!
}

type Produit {
  id: ID!
  libelle: String!
  prix: Decimal!
  categories: [Categorie!]!
}

type Categorie {
  id: ID!
  nom: String!
  produits: [Produit!]!
}

type Query {
  commande(id: ID!): Commande
  produit(id: ID!): Produit
  categorie(id: ID!): Categorie
}

type Mutation {
  passerCommande(input: PasserCommandeInput!): Commande!
}

input PasserCommandeInput {
  adresseLivraison: AdresseInput!
  lignes: [LigneInput!]!
}

input LigneInput {
  produitId: ID!
  quantite: Int!
}

input AdresseInput {
  rue: String!
  codePostal: String!
  ville: String!
}
```

- **Composition.** `LigneDeCommande` et `Adresse` n'ont ni `id` global ni point d'entrée dans `Query` : on ne les atteint qu'à travers leur commande. La mutation crée le tout et ses parties en une fois. Son entrée ne contient pas le prix, car c'est le serveur qui le copie depuis le produit.
- **Agrégation.** `Produit` et `Categorie` sont des types à part entière, accessibles depuis `Query`. Le graphe permet de les parcourir dans les deux sens.
- **Coût.** Le client choisit la profondeur de la requête, et le serveur en paie le prix. Les lignes sont lues avec la commande, par la même jointure ou dans le même document. Le champ `produit` de chaque ligne, lui, déclenche un resolver : sans précaution, N lignes donnent N lectures, c'est le problème du N+1. Un *DataLoader* regroupe les identifiants demandés en une seule requête `WHERE id IN (…)`.
- **Cycles.** Le chemin `categorie → produits → categories → produits…` n'a pas de fin. Il faut limiter la profondeur ou la complexité des requêtes acceptées.

## gRPC

```protobuf
syntax = "proto3";

package boutique.v1;

import "google/protobuf/timestamp.proto";
import "google/type/money.proto";

message Commande {
  string id = 1;
  string client_id = 2;
  google.protobuf.Timestamp passee_le = 3;
  StatutCommande statut = 4;
  Adresse adresse_livraison = 5;         // composition : message imbriqué
  repeated LigneDeCommande lignes = 6;   // composition : liste imbriquée
}

message LigneDeCommande {
  int32 numero = 1;
  string produit_id = 2;                 // association : simple identifiant
  string libelle = 3;                    // copié au moment de la commande
  int32 quantite = 4;
  google.type.Money prix_unitaire = 5;   // copié au moment de la commande
}

message Adresse {
  string rue = 1;
  string code_postal = 2;
  string ville = 3;
}

enum StatutCommande {
  STATUT_COMMANDE_UNSPECIFIED = 0;
  STATUT_COMMANDE_PAYEE = 1;
  STATUT_COMMANDE_EXPEDIEE = 2;
}

message Produit {
  string id = 1;
  string libelle = 2;
  google.type.Money prix = 3;
  repeated string categorie_ids = 4;     // agrégation : identifiants
}

service CommandeService {
  rpc GetCommande(GetCommandeRequest) returns (Commande);
}

service CatalogueService {
  rpc BatchGetProduits(BatchGetProduitsRequest) returns (BatchGetProduitsResponse);
}

message GetCommandeRequest { string id = 1; }
message BatchGetProduitsRequest { repeated string ids = 1; }
message BatchGetProduitsResponse { repeated Produit produits = 1; }
```

- **Composition.** Les parties sont des messages imbriqués (`Adresse`, `repeated LigneDeCommande`). Elles voyagent avec le tout, typées et sérialisées ensemble.
- **Agrégation et association.** Le message ne contient que des identifiants (`produit_id`, `categorie_ids`). Le produit relève souvent d'un autre service, ici `CatalogueService`. Pour obtenir les détails, on fait un seul appel groupé (`BatchGetProduits`) plutôt qu'un appel par ligne.
- **Sélection des champs.** gRPC n'a pas de liens hypermédia, et le client ne choisit pas ses champs par défaut. La convention est d'ajouter un `google.protobuf.FieldMask` (`read_mask`) à la requête.
- **Évolution du contrat.** Les numéros de champ font partie du contrat et ne se réutilisent jamais. Remplacer une référence par un message imbriqué demande donc un nouveau champ.

## Synthèse

| | REST | GraphQL | gRPC |
|---|---|---|---|
| Composition | Dans la représentation du tout, URL imbriquée | Champ imbriqué, type sans `id`, absent de `Query` | Message imbriqué, `repeated` |
| Agrégation, association | Lien vers une ressource canonique | Type à part entière, parcourable | Identifiant |
| Obtenir l'objet référencé | Seconde requête, ou `expand` | Même requête, resolver avec DataLoader | Second appel, groupé |
| Créer le tout | Un `POST` avec ses parties | Une mutation avec un `input` imbriqué | Un `rpc` avec un message imbriqué |

## Ce qu'il faut retenir du chapitre

La composition trace une frontière. Ce qui vit ensemble est stocké ensemble (cascade en SQL, document unique) et voyage ensemble (même réponse, message imbriqué). L'agrégation et l'association traversent cette frontière par une référence. Chaque technologie fait payer ce passage à sa façon : une jointure, une lecture de plus, un second appel ou un resolver.
