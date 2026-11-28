---
title: "II.1.1 Pourquoi on rejoue"
weight: 1
aliases:
  - /docs/idempotence/pourquoi/
---

# II.1.1 Pourquoi on rejoue

## Trois façons d'échouer

Quand un appel réseau n'obtient pas de réponse, trois situations sont possibles.

1. **La requête s'est perdue en route.** Le serveur n'a rien reçu, rien n'a eu lieu.
2. **Le traitement a échoué.** Le serveur a reçu la requête, mais une erreur l'a interrompu : rien n'a eu lieu, ou seulement une partie si le traitement n'était pas transactionnel.
3. **La réponse s'est perdue au retour.** Le serveur a tout fait. Seul l'appelant l'ignore.

Vu de l'appelant, les trois se ressemblent : un délai dépassé, une connexion coupée. Il ne peut pas savoir dans quelle situation il se trouve. Ne pas rejouer, c'est risquer de perdre une commande dans les cas 1 et 2. Rejouer, c'est risquer de la doubler dans le cas 3.

![Diagramme de séquence : le navigateur envoie le paiement, la boutique débite la banque, sa réponse se perd ; le navigateur rejoue et la boutique débite une seconde fois](reponse-perdue.svg)

Il n'existe pas de troisième voie. La seule solution est de rendre le rejeu sans danger, c'est-à-dire de rendre l'opération idempotente.

## D'où viennent les rejeux

On pense d'abord au client qui appuie deux fois sur « Payer ». Les rejeux viennent pourtant de partout, et la plupart ne sont décidés par personne :

- **l'utilisateur** : double clic, bouton « Actualiser », bouton « Retour » suivi d'un nouvel envoi du formulaire ;
- **le client HTTP** : beaucoup de bibliothèques et de SDK rejouent automatiquement après une coupure réseau ou une erreur 503 ;
- **l'infrastructure** : un répartiteur de charge ou un maillage de services (*service mesh*) peut renvoyer une requête vers une autre instance ;
- **les files de messages** : elles garantissent presque toutes une livraison « au moins une fois ». Un message dont l'accusé de réception s'est perdu est livré de nouveau ;
- **le code lui-même** : la transaction `SERIALIZABLE` du [chapitre I.3](../../../donnees/transactions/isolation/), qu'il faut rejouer après une erreur de sérialisation.

> [!WARNING]
> Désactiver le bouton « Payer » après le premier clic améliore l'expérience, mais ne garantit rien. Le rejeu peut venir du réseau, du client HTTP ou d'un second onglet. La protection doit être côté serveur.

## Ce que dit HTTP

La spécification HTTP (RFC 9110) classe les méthodes selon deux propriétés.

| Méthode | Sûre (ne modifie rien) | Idempotente | Exemple dans la boutique |
|---|---|---|---|
| `GET` | oui | oui | Lire la commande c42 |
| `PUT` | non | oui | Remplacer l'adresse de livraison de la commande c42 |
| `DELETE` | non | oui | Supprimer le panier |
| `POST` | non | **non** | Payer, créer une commande |
| `PATCH` | non | **non**, en général | Ajouter un article au panier |

Deux précisions évitent les malentendus.

- **L'idempotence porte sur l'état du serveur, pas sur la réponse.** Le premier `DELETE /paniers/p9` répond `204`, le second `404`. La méthode reste idempotente : après un ou deux appels, le panier n'existe plus.
- **Ce n'est qu'une promesse.** HTTP déclare `PUT` idempotent, mais c'est au serveur de le rendre vrai. Un `PUT` qui incrémente un compteur ne l'est pas.

Les clients et l'infrastructure se fient à cette classification : ils rejouent volontiers un `GET` ou un `PUT`, jamais un `POST`. Or c'est justement `POST` qui crée les commandes et les paiements. La [page suivante](../cle/) montre comment le rendre idempotent lui aussi.
