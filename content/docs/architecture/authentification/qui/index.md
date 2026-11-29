---
title: "III.6.1 Qui es-tu, qu'as-tu le droit de faire"
weight: 1
---

# III.6.1 Qui es-tu, qu'as-tu le droit de faire

## Deux questions, deux réponses HTTP

- **L'authentification** établit **qui** fait la demande : Ana, le service de paiement, un script de la comptabilité. Sans identité prouvée, la réponse est `401 Unauthorized` (le nom est historique : il veut dire « non authentifié »).
- **L'autorisation** décide si cette identité a **le droit** de faire cette action sur cette ressource. Identité connue mais droit refusé : `403 Forbidden`, ou `404 Not Found` quand il ne faut même pas révéler que la ressource existe ([chapitre II.5](../../../echanges/erreurs-api/codes-http/)).

Les deux se vérifient à chaque requête, et l'autorisation dépend presque toujours de la ressource : Ana peut lire **ses** commandes, pas celles de Bob. C'est la différence entre « est-ce un client ? » et « est-ce **sa** commande ? », et c'est la seconde qu'on oublie.

## Sessions ou jetons

Une fois Ana authentifiée, il faut s'en souvenir d'une requête à l'autre. Deux familles :

| | Session côté serveur | Jeton autoporteur (JWT) |
|---|---|---|
| Ce que garde le client | un identifiant opaque, dans un cookie | le jeton, qui contient l'identité et les droits |
| Ce que garde le serveur | la session (en base, dans Redis) | rien : il vérifie une signature |
| Vérifier une requête | une lecture de la session | un calcul de signature, sans aller-retour |
| Révoquer (déconnexion, vol) | supprimer la session : immédiat | impossible avant l'expiration, sauf liste noire |
| Usage typique | une application web et son propre serveur | des API appelées par plusieurs clients, des services entre eux |

Le jeton autoporteur évite une lecture par requête, et c'est précieux quand dix services doivent vérifier la même identité. Il se paie en **révocation** : un jeton volé reste valide jusqu'à son expiration. D'où des jetons d'accès courts, de cinq à quinze minutes, renouvelés par un jeton de rafraîchissement, lui révocable ([page suivante](../oauth-oidc/)).

Pour une application web classique, la session dans un cookie `HttpOnly; Secure; SameSite=Lax` reste souvent le meilleur choix : le JavaScript de la page ne peut pas lire le cookie, donc un script injecté ne peut pas le voler.

## Ne pas gérer les mots de passe soi-même

Stocker des mots de passe, c'est s'engager à les hacher correctement (Argon2id, scrypt ou bcrypt, jamais un simple SHA-256), à limiter les essais, à proposer un second facteur, à gérer l'oubli, la réinitialisation, les comptes compromis. Chacun de ces points est un incident possible.

La pratique courante est de **déléguer l'authentification** à un **fournisseur d'identité** : un produit dédié (Keycloak, Authentik, Zitadel), un service en ligne, ou l'annuaire de l'entreprise. L'application ne voit jamais le mot de passe : elle reçoit la preuve que l'utilisateur s'est authentifié, sous forme de jetons. Le protocole qui encadre cet échange est OAuth 2, complété par OpenID Connect : c'est l'objet de la [page suivante](../oauth-oidc/).
