---
title: "B.3 Formats et messages"
weight: 3
---

# B.3 Formats et messages

Chaque format a ses habitudes, souvent fixées par son guide de style officiel. Les respecter rend le code généré et les outils de l'écosystème naturels à utiliser.

| Concept | Convention | Exemple | Expression régulière | Source |
|---|---|---|---|---|
| Champ JSON | `camelCase` | `montantCentimes` | `^[a-z][a-z0-9]*([A-Z][a-z0-9]+)*$` | Google JSON Style Guide |
| Champ JSON, variante | `snake_case` | `montant_centimes` | `^[a-z][a-z0-9]*(_[a-z0-9]+)*$` | Zalando RESTful API Guidelines |
| Élément XML | `PascalCase` | `LigneCommande` | `^[A-Z][a-z0-9]+([A-Z][a-z0-9]+)*$` | usage (UBL, OASIS) |
| Attribut XML | `camelCase` | `devise` | `^[a-z][a-z0-9]*([A-Z][a-z0-9]+)*$` | usage |
| En-tête HTTP propre | `Mots-Avec-Tirets` | `Idempotency-Key` | `^[A-Z][a-z0-9]*(-[A-Z][a-z0-9]*)*$` | usage des RFC |
| Paquet Protobuf | minuscules, avec version | `boutique.commande.v1` | `^[a-z][a-z0-9]*(\.[a-z][a-z0-9]*)*\.v\d+$` | Protobuf Style Guide, buf |
| Message, service, énumération Protobuf | `PascalCase` | `CommandePayee` | `^[A-Z][a-z0-9]+([A-Z][a-z0-9]+)*$` | Protobuf Style Guide |
| Champ Protobuf | `snake_case` | `montant_centimes` | `^[a-z][a-z0-9]*(_[a-z0-9]+)*$` | Protobuf Style Guide |
| Valeur d'énumération Protobuf | `SCREAMING_SNAKE_CASE`, préfixée | `STATUT_COMMANDE_PAYEE` | `^[A-Z][A-Z0-9]*(_[A-Z0-9]+)*$` | Protobuf Style Guide |
| Type GraphQL | `PascalCase` | `LigneDeCommande` | `^[A-Z][a-z0-9]+([A-Z][a-z0-9]+)*$` | spécification GraphQL |
| Champ, argument GraphQL | `camelCase` | `prixUnitaire` | `^[a-z][a-z0-9]*([A-Z][a-z0-9]+)*$` | spécification GraphQL |
| Valeur d'énumération GraphQL | `SCREAMING_SNAKE_CASE` | `EN_ATTENTE` | `^[A-Z][A-Z0-9]*(_[A-Z0-9]+)*$` | spécification GraphQL |
| Type d'événement | `PascalCase`, au participe passé | `CommandePayee` | `^[A-Z][a-z0-9]+([A-Z][a-z0-9]+)*$` | [chapitre II.3](../../../echanges/sync-async/commande-evenement/) |
| Commande (message) | `PascalCase`, à l'impératif | `PreparerColis` | idem | [chapitre II.3](../../../echanges/sync-async/commande-evenement/) |
| Sujet, topic | minuscules, points entre les niveaux | `boutique.commande.payee` | `^[a-z][a-z0-9]*(-[a-z0-9]+)*(\.[a-z][a-z0-9]*(-[a-z0-9]+)*)+$` | usage (NATS, Kafka) |

## JSON : `camelCase` ou `snake_case`

Les deux sont des standards de fait. `camelCase` est l'écriture naturelle de JavaScript et des API de Google ; `snake_case` celle de Python et de nombreuses API publiques. Ce livre lui-même mélange les deux d'un chapitre à l'autre, ce qu'une vraie API ne doit pas faire. On choisit **une** écriture par API, et on l'applique aussi aux paramètres de requête.

Protobuf résout la question pour ses propres API : les champs s'écrivent en `snake_case` dans le `.proto`, et la représentation JSON les convertit automatiquement en `camelCase` (`montant_centimes` → `montantCentimes`).

## En-têtes HTTP

Les noms d'en-tête ne sont pas sensibles à la casse : HTTP/2 et HTTP/3 les transmettent même en minuscules. L'usage, pour la documentation et le code, reste l'écriture des RFC : `Content-Type`, `Retry-After`, `Idempotency-Key`. Quelques en-têtes historiques font exception (`ETag`, `WWW-Authenticate`), et l'expression régulière ci-dessus les refuserait.

Le préfixe `X-` pour les en-têtes propres à une application est **déconseillé** depuis la RFC 6648 : un en-tête utile finit par être normalisé, et le préfixe devient un poids. On écrit `Idempotency-Key`, pas `X-Idempotency-Key`.

## Événements et sujets

Le **type** d'un événement dit ce qui s'est passé (`CommandePayee`), le **sujet** dit où le publier. Un sujet hiérarchique permet de s'abonner à une famille :

```text
boutique.commande.payee
boutique.commande.expediee
boutique.paiement.rembourse
```

Un consommateur s'abonne à `boutique.commande.*` (NATS) pour tous les événements d'une commande. L'ordre `domaine.entité.événement` va du plus large au plus précis.

## Valeurs d'énumération Protobuf

Le guide de style Protobuf demande de **préfixer** chaque valeur par le nom de l'énumération, et de réserver la valeur 0 à l'absence de valeur :

```protobuf
enum StatutCommande {
  STATUT_COMMANDE_UNSPECIFIED = 0;
  STATUT_COMMANDE_PAYEE = 1;
  STATUT_COMMANDE_EXPEDIEE = 2;
}
```

Le préfixe évite les collisions : en Protobuf (comme en C), les valeurs d'énumération partagent l'espace de noms du paquet. La valeur 0 est celle que reçoit un champ absent ; lui donner un sens (`PAYEE`) ferait passer un message incomplet pour une commande payée.
