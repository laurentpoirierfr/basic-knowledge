---
title: "II.5.1 Les codes HTTP"
weight: 1
---

# II.5.1 Les codes HTTP

Le code de statut est la partie d'une réponse que **tout le monde** lit : le client, mais aussi les répartiteurs de charge, les caches, les tableaux de bord de supervision, les bibliothèques de rejeu. Il doit donc dire la vérité, même quand le corps de la réponse détaille l'erreur.

![Les familles de codes HTTP : 2xx succès, 4xx la requête est en cause, 5xx le serveur est en cause](familles.svg)

## La règle : à qui revient la faute

- **`4xx` : la requête est en cause.** Le client a envoyé quelque chose d'invalide, d'interdit, ou d'incompatible avec l'état de la ressource. La rejouer telle quelle donnera le même résultat : il faut la corriger.
- **`5xx` : le serveur est en cause.** La requête était correcte, le serveur n'a pas su la traiter. Elle pourra réussir plus tard ; on la rejoue si l'opération est idempotente ([chapitre II.1](../../idempotence/rejeu/)).

Cette répartition décide de la suite : un `5xx` déclenche des alertes et des rejeux, un `4xx` non. Classer une erreur de saisie en `500` réveille l'équipe d'astreinte pour une faute de frappe d'un client ; classer une base indisponible en `400` empêche tout rejeu automatique.

## Les codes à connaître

| Code | Sens | Dans la boutique | Rejouer ? |
|---|---|---|---|
| `200 OK` | succès, avec un corps | lire une commande | |
| `201 Created` | ressource créée, adresse dans `Location` | `POST /commandes` | |
| `202 Accepted` | accepté, traité plus tard ([chapitre II.3](../../sync-async/choisir/)) | lancer un export | |
| `204 No Content` | succès, sans corps | `PUT` d'une fiche | |
| `400 Bad Request` | requête mal formée : JSON illisible, paramètre de type faux | `?limite=beaucoup` | non |
| `401 Unauthorized` | pas authentifié : jeton absent ou expiré | jeton périmé | après réauthentification |
| `403 Forbidden` | authentifié, mais pas autorisé | lire la commande d'un autre client | non |
| `404 Not Found` | la ressource n'existe pas (ou on ne veut pas dire qu'elle existe) | `/commandes/c99` | non |
| `409 Conflict` | contradiction avec l'état de la ressource | rupture de stock, doublon | après avoir relu l'état |
| `412 Precondition Failed` | `If-Match` ne correspond plus ([chapitre I.4](../../../donnees/verrouillage/optimiste/)) | version périmée | après avoir relu |
| `422 Unprocessable Content` | bien formée, mais des valeurs invalides | quantité nulle, produit manquant | non |
| `428 Precondition Required` | une précondition est exigée | `PUT` sans `If-Match` | avec `If-Match` |
| `429 Too Many Requests` | trop de requêtes, attendre `Retry-After` | limite de débit atteinte | oui, après le délai |
| `500 Internal Server Error` | erreur inattendue, souvent un bogue | panique dans un gestionnaire | prudemment |
| `502 Bad Gateway`, `504 Gateway Timeout` | un service en amont a échoué, ou trop tardé | le prestataire de paiement | oui |
| `503 Service Unavailable` | indisponible pour un moment, attendre `Retry-After` | base de données hors service | oui, après le délai |

Le code `422` s'appelait *Unprocessable Entity* avant la RFC 9110 ; c'est encore le libellé de Go (`http.StatusUnprocessableEntity`).

## Les erreurs classiques

- **`200` avec une erreur dans le corps.** `{"succes": false, "erreur": "stock insuffisant"}` avec un `200` : les caches peuvent garder la réponse, la supervision compte un succès, et chaque client doit inspecter le corps de toutes les réponses pour savoir si elles ont réussi. Une erreur a un code d'erreur.
- **`500` pour une erreur du client.** Une saisie invalide n'est pas une panne. Le `500` doit rester réservé à ce qui est inattendu, pour qu'une hausse des `500` signifie vraiment « il y a un problème chez nous ».
- **`400` à tout faire.** Un client ne distingue pas un JSON illisible (`400`), une valeur refusée (`422`) et un conflit d'état (`409`) s'ils partagent le même code. Le type du problème précise encore ([page suivante](../problem-json/)), mais le code donne la première orientation.
- **`401` et `403` confondus.** `401` : « je ne sais pas qui vous êtes » (le client doit s'authentifier, et la réponse porte `WWW-Authenticate`). `403` : « je sais qui vous êtes, et c'est non ».
- **Révéler ce qui existe.** Répondre `403` à la commande d'un autre client confirme qu'elle existe. Pour une ressource privée, on répond `404` aux autres clients : c'est la défense contre l'énumération des identifiants vue au [chapitre I.2](../../../donnees/choix-cle/lecture-recherche/).

## Un code pour une règle métier ?

« Rupture de stock », « paiement refusé », « commande déjà expédiée » : ces erreurs métier n'ont pas de code HTTP dédié. Deux choix sont défendables :

- **`409 Conflict`** quand la requête est correcte mais contredit l'**état** du système (le stock a changé, la commande est déjà expédiée). C'est le choix de la démonstration pour la rupture de stock.
- **`422 Unprocessable Content`** quand la requête est **en elle-même** inacceptable (une quantité au-delà du maximum autorisé par commande).

Le code `402 Payment Required` est réservé « pour un usage futur » par la norme ; certains prestataires de paiement l'utilisent pour une carte refusée. Dans tous les cas, c'est le **type** du problème, dans le corps de la réponse, qui identifie précisément la règle enfreinte.
