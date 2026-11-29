---
title: "B.2 API REST : du modèle UML aux ressources"
weight: 2
---

# B.2 API REST : du modèle UML aux ressources

Une API REST expose des **ressources**, désignées par des **noms**, et manipulées par les méthodes HTTP. Le modèle UML du domaine ([chapitre I.1](../../../donnees/composition-agregation/)) contient déjà ces noms : chaque élément du diagramme de classes a sa traduction en URL, en paramètre ou en champ. Cette page donne les règles de cette traduction.

## Du diagramme de classes à l'arbre des ressources

![Du diagramme de classes de la boutique à l'arbre des ressources REST : classe, composition, agrégation, association, opération et nom composé](uml-vers-api.svg)

| Élément UML | Devient | Exemple |
|---|---|---|
| Classe | une **collection**, au pluriel, en `kebab-case` | `Commande` → `/commandes` |
| Instance | un élément de la collection, par son identifiant | `/commandes/{commandeId}` |
| Nom de classe composé | des mots séparés par des tirets | `PointRelais` → `/points-relais` |
| Attribut | un **champ** de la représentation, en `camelCase` | `passeeLe` → `"passeeLe"` |
| Composition | une **sous-ressource** : la partie n'existe que dans son tout | `/commandes/{commandeId}/lignes/{numero}` |
| Agrégation | un **lien** vers l'URL canonique de la partie | `/categories/{categorieId}/produits/{produitId}`, et `/produits/{produitId}` |
| Association | un **lien**, ou une vue filtrée | `"client": {"id": "u7", "href": "/clients/u7"}` ; `/clients/{clientId}/commandes` |
| Énumération | des valeurs en `SCREAMING_SNAKE_CASE` | `StatutCommande` → `"PAYEE"`, `"EN_ATTENTE"` |
| Opération qui change l'état | une ressource **nommée par un nom**, créée par `POST` | `annuler()` → `POST /commandes/{commandeId}/annulation` |
| Opération de calcul, sans effet | une ressource calculée, lue par `GET` | `calculerFrais()` → `GET /paniers/{panierId}/frais-de-port` |

Trois règles reviennent dans tout le tableau :

1. **Des noms, jamais des verbes, dans le chemin.** Le verbe est la méthode HTTP : `POST /commandes` crée, `GET /commandes/c42` lit, `DELETE /paniers/p9` supprime. `/creerCommande` ou `/commandes/c42/annuler` réinventent les méthodes HTTP et cassent leurs garanties (`GET` sûr, `PUT` et `DELETE` idempotents, [chapitre II.1](../../../echanges/idempotence/pourquoi/)).
2. **Une seule URL canonique par ressource.** Un produit rangé dans deux catégories reste `/produits/{produitId}`. Le chemin `/categories/{categorieId}/produits/{produitId}` désigne le **lien** entre les deux : `PUT` le crée, `DELETE` le retire sans supprimer le produit.
3. **Pas plus de deux niveaux d'imbrication.** `/commandes/{commandeId}/lignes/{numero}` est lisible ; `/clients/{clientId}/commandes/{commandeId}/lignes/{numero}` répète une information que la commande porte déjà.

## Un concept, une écriture par couche

![Le prix unitaire d'une ligne de commande, nommé dans chaque couche selon sa convention](un-concept.svg)

Les **mots** viennent du modèle et ne changent pas ; seule l'**écriture** suit la convention de chaque couche. Changer de mot en route (`prixUnitaire` en JSON, `unit_price` en base, `PU` dans le code) oblige chaque lecteur à traduire, et crée des erreurs. La conversion entre écritures est mécanique : le paquet Go de la [page B.5](../verifier/) la fait.

Le pluriel, lui, ne se calcule pas : `prix` reste `prix`, `travail` devient `travaux`, `point-relais` devient `points-relais`. On l'écrit à la main, une fois, dans le glossaire du projet.

## Les chemins

| Règle | Bon | À éviter |
|---|---|---|
| Collections au pluriel | `/commandes` | `/commande` |
| Segments en minuscules, mots séparés par des tirets | `/points-relais` | `/pointsRelais`, `/points_relais` |
| Paramètres de chemin en `camelCase`, entre accolades dans la documentation | `/commandes/{commandeId}` | `/commandes/{commande_id}`, `/commandes/{id}` quand il y en a plusieurs |
| Pas de barre oblique finale | `/commandes` | `/commandes/` |
| Pas d'extension de format | `Accept: application/json` | `/commandes.json` |
| Version en tête, si elle est dans le chemin ([chapitre II.4](../../../echanges/evolution-api/changer/)) | `/v2/commandes` | `/commandes/v2` |

Expression régulière d'un chemin conforme, hors version :

```text
^(/([a-z][a-z0-9]*(-[a-z0-9]+)*|\{[a-z][a-z0-9]*([A-Z][a-z0-9]+)*\}))+$
```

Elle accepte `/commandes/{commandeId}/lignes` et `/points-relais`, et refuse `/Commandes`, `/commandes/{commande_id}`, `/points_relais` et `/commandes/`. Elle ne peut pas vérifier qu'une collection est au pluriel : c'est le rôle de la revue de l'API.

## Les paramètres de requête

Les filtres, le tri et la pagination passent dans la chaîne de requête, en `camelCase`, avec des noms stables d'une ressource à l'autre :

```http
GET /commandes?clientId=u7&statut=PAYEE&passeeApres=2026-11-01T00:00:00Z&tri=-passeeLe&limite=20&apres=c41
```

| Paramètre | Rôle | Convention |
|---|---|---|
| `<champ>=<valeur>` | filtre d'égalité sur un champ | le nom du champ de la représentation : `statut`, `clientId` |
| `<champ>Avant`, `<champ>Apres` | filtre d'intervalle | `passeeApres`, `prixCentimesMax` |
| `tri` | tri, `-` pour décroissant | `tri=-passeeLe,id` |
| `limite`, `apres` | pagination par curseur ([chapitre I.2](../../../donnees/choix-cle/lecture-recherche/)) | `apres` reçoit la dernière clé de la page précédente |
| `champs` | sélection des champs renvoyés | `champs=id,statut,montantCentimes` |

## Les représentations

La représentation d'une ressource reprend les attributs du modèle, en `camelCase` :

```json
{
  "id": "c42",
  "statut": "PAYEE",
  "passeeLe": "2026-11-29T10:15:00+01:00",
  "montantCentimes": 3990,
  "devise": "EUR",
  "client": {"id": "u7", "href": "/clients/u7"},
  "lignes": [
    {"numero": 1, "quantite": 1, "prixUnitaire": 3990,
     "produit": {"id": "p3", "href": "/produits/p3", "libelle": "Moulin à café"}}
  ]
}
```

- **Les identifiants sont des chaînes**, même quand la base utilise un entier : un client ne doit pas faire de calcul dessus, et l'API reste libre de passer aux UUID ([chapitre I.2](../../../donnees/choix-cle/)).
- **Une unité dans le nom** quand le champ en a une : `montantCentimes`, `delaiSecondes`, `poidsGrammes`. Un champ `montant` seul laisse deviner l'unité, et le [chapitre II.4](../../../echanges/evolution-api/compatibilite/) montre ce que coûte une unité changée en silence.
- **Les dates en RFC 3339, avec décalage** ([chapitre I.7](../../../donnees/temps-argent/instant/)), et un nom qui dit ce qu'elles marquent : `passeeLe`, `expireLe`.
- **Les booléens comme des affirmations** : `estActif`, `aEteLivre`, jamais `actif: "oui"`.
- **Les valeurs d'énumération en `SCREAMING_SNAKE_CASE`** : `"EN_ATTENTE"`. Elles se distinguent ainsi d'un texte libre, et se transposent telles quelles en Protobuf et en GraphQL.

## Les opérations : des noms d'actions

Annuler une commande, rembourser un paiement, valider un panier : ce sont des opérations du modèle. Deux façons de les nommer en REST, sans verbe dans le chemin :

| Approche | Exemple | Quand |
|---|---|---|
| Créer une ressource qui représente l'action | `POST /commandes/{commandeId}/annulation` avec le motif ; `GET` la relit | l'action a des données, un historique, ou peut échouer |
| Modifier l'état de la ressource | `PATCH /commandes/{commandeId}` avec `{"statut": "ANNULEE"}` | une simple transition d'état, sans autre donnée |

La première est la plus robuste : l'annulation devient une ressource qu'on peut consulter, journaliser et rendre idempotente ([chapitre II.1](../../../echanges/idempotence/cle/)). Le nom de la ressource est le **nom de l'action**, au singulier quand il n'y en a qu'une par commande (`annulation`), au pluriel quand il peut y en avoir plusieurs (`remboursements`).

## Récapitulatif

| Élément | Convention | Exemple |
|---|---|---|
| Collection | `kebab-case`, pluriel | `/points-relais` |
| Paramètre de chemin | `camelCase` | `{pointRelaisId}` |
| Paramètre de requête | `camelCase` | `passeeApres` |
| Champ de représentation | `camelCase`, unité dans le nom | `montantCentimes` |
| Valeur d'énumération | `SCREAMING_SNAKE_CASE` | `EN_ATTENTE` |
| Action | nom de l'action, ressource créée par `POST` | `/commandes/{commandeId}/annulation` |
| En-tête propre à l'API | `Mots-Avec-Tirets` | `Idempotency-Key` |

Sources : *Google API Design Guide* (ressources, collections, méthodes), *Microsoft REST API Guidelines*, *Zalando RESTful API Guidelines* (qui retient `snake_case` pour les champs JSON : l'important est de choisir une fois).
