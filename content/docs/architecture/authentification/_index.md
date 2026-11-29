---
title: "III.6 Authentification et autorisation"
bookCollapseSection: true
weight: 6
---

# Chapitre III.6 — Authentification et autorisation

Deux questions, souvent confondues : **qui es-tu ?** (l'authentification) et **as-tu le droit ?** (l'autorisation). La première se délègue de plus en plus à un fournisseur d'identité, avec OAuth 2 et OpenID Connect, qui délivrent des jetons, souvent des JWT. La seconde reste toujours à la charge de l'application, et c'est elle qui fuit le plus souvent.

## Le fil rouge : « Mes commandes », vu par un attaquant

Ana se connecte à la boutique et consulte ses commandes. Un attaquant cherche à lire celles de Bob : en fabriquant un jeton, en réutilisant un jeton périmé ou destiné à une autre API, ou simplement en changeant le numéro de commande dans l'URL. La démonstration, écrite en Go, oppose un vérificateur naïf à un vérificateur correct :

| Ce que montre la démonstration | Résultat |
|---|---|
| Le contenu d'un JWT | lisible sans aucune clé |
| Cinq jetons piégés : contenu modifié, `alg: none`, confusion d'algorithme, expiré, mauvaise audience | le naïf en accepte 4 ; le correct les refuse tous |
| Ana demande la commande de Bob avec son propre jeton, valide | 200 et la commande de Bob si l'API ne vérifie que le jeton ; 404 si elle vérifie le propriétaire |
| Une requête SQL sans `WHERE client = …` | PostgreSQL ne renvoie que les commandes du client déclaré, grâce à la sécurité au niveau des lignes |

## Plan du chapitre

1. [Qui es-tu, qu'as-tu le droit de faire](qui/) : authentifier et autoriser, sessions ou jetons, déléguer à un fournisseur d'identité.
2. [OAuth 2 et OpenID Connect](oauth-oidc/) : les rôles, le flux par code d'autorisation avec PKCE, les jetons et les portées.
3. [Les pièges](pieges/) : les JWT mal vérifiés, l'autorisation au niveau de l'objet, la défense en profondeur dans PostgreSQL.
