---
title: "III.6.2 OAuth 2 et OpenID Connect"
weight: 2
---

# III.6.2 OAuth 2 et OpenID Connect

## Deux protocoles, deux rôles

- **OAuth 2** (RFC 6749) est un protocole d'**autorisation déléguée** : il permet à une application d'obtenir un **jeton d'accès** pour appeler une API au nom d'un utilisateur, sans connaître son mot de passe.
- **OpenID Connect** (OIDC) ajoute à OAuth 2 la couche d'**authentification** qui lui manquait : un **jeton d'identité** qui dit qui est l'utilisateur, une adresse standard pour lire son profil, et un document de découverte (`/.well-known/openid-configuration`) qui publie les adresses et les clés du fournisseur.

Quatre acteurs :

| Rôle | Dans la boutique |
|---|---|
| Le **propriétaire de la ressource** | Ana |
| Le **client** | l'application de la boutique, qui veut lire les commandes d'Ana |
| Le **serveur d'autorisation** | le fournisseur d'identité : il authentifie Ana et délivre les jetons |
| Le **serveur de ressources** | l'API commandes, qui vérifie le jeton d'accès |

## Le flux par code d'autorisation, avec PKCE

C'est le flux à utiliser pour tout client où un utilisateur se connecte, application web comme application mobile :

![Le flux par code d'autorisation avec PKCE : la boutique redirige Ana vers le serveur d'autorisation, Ana s'y authentifie, la boutique échange le code et son secret contre des jetons, puis appelle l'API avec le jeton d'accès](flux-code.svg)

Le code d'autorisation passe par le navigateur, donc il peut fuir : historique, journaux d'un proxy, application malveillante sur un téléphone. **PKCE** (*Proof Key for Code Exchange*, RFC 7636) le rend inutile à un voleur : la boutique tire un secret, n'en envoie que le haché au début, et doit présenter le secret lui-même pour échanger le code. Les recommandations actuelles (OAuth 2.0 Security Best Current Practice, RFC 9700) rendent PKCE obligatoire pour les clients publics (applications mobiles, applications web sans serveur) et le recommandent pour tous ; elles interdisent l'ancien flux « mot de passe » et déconseillent le flux « implicite ».

## Trois jetons, trois usages

| Jeton | Destinataire | Contenu | Durée de vie |
|---|---|---|---|
| **Jeton d'accès** | l'API (serveur de ressources) | qui, pour quelle API (`aud`), quelles portées | courte : de 5 à 15 min |
| **Jeton d'identité** (OIDC) | le client | qui s'est connecté, quand, comment | courte, lu une fois à la connexion |
| **Jeton de rafraîchissement** | le serveur d'autorisation | de quoi obtenir un nouveau jeton d'accès | longue, révocable, à usage unique de préférence |

Deux erreurs fréquentes : envoyer le **jeton d'identité** à une API (il est destiné au client, pas à l'API ; son `aud` est l'identifiant du client), et garder un **jeton d'accès** de plusieurs heures pour éviter de gérer le rafraîchissement.

## Les portées et les droits

Une **portée** (*scope*) limite ce qu'un jeton permet : `commandes:lire`, `commandes:ecrire`, `catalogue:administrer`. Le client demande les portées dont il a besoin, l'utilisateur y consent, et l'API vérifie que le jeton porte la portée requise par la route.

Une portée dit ce que le **client** a le droit de faire au nom de l'utilisateur, pas sur **quelles données** : `commandes:lire` permet de lire des commandes, mais ne dit pas lesquelles. Le jeton d'Ana et celui de Bob portent la même portée. Vérifier que la commande appartient à celui qui la demande reste le travail de l'API ([page suivante](../pieges/)).

## Entre services

Quand le service commande appelle le service paiement sans utilisateur derrière (un traitement de nuit, un consommateur de messages), il utilise le flux **client credentials** : il s'authentifie lui-même auprès du serveur d'autorisation, avec un secret ou une clé, et reçoit un jeton d'accès à son propre nom, avec des portées limitées à ce dont il a besoin. Quand l'appel se fait au nom d'Ana, on propage son jeton, ou on l'échange contre un jeton destiné au service suivant (*token exchange*, RFC 8693), pour que chaque API reçoive un jeton à sa propre audience.

La [page suivante](../pieges/) montre ce qui arrive quand une API vérifie mal ces jetons.
