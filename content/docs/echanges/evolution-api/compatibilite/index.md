---
title: "II.4.1 Ce qui casse un client"
weight: 1
---

# II.4.1 Ce qui casse un client

## Deux sens de compatibilité

![Rétrocompatibilité : une API v2 sert encore les clients v1 ; compatibilité ascendante : un lecteur v1 lit encore ce que produit la v2](sens.svg)

- **Rétrocompatibilité** (*backward compatibility*) : la nouvelle version du serveur sert encore les clients écrits pour l'ancienne. C'est l'exigence de toute API publique : on ne met pas à jour toutes les applications mobiles le jour d'un déploiement.
- **Compatibilité ascendante** (*forward compatibility*) : un lecteur écrit pour l'ancienne version comprend encore ce que produit une version plus récente. C'est l'exigence des événements : la boutique publie `CommandePayee` en version 2 pendant que l'entrepôt lit encore en version 1.

Une requête doit être rétrocompatible : le serveur accepte ce qu'envoient les anciens clients. Une réponse ou un événement doit être lisible par les anciens lecteurs.

## Ce que la démonstration montre

Le programme [`exemples/evolution-api`](https://github.com/laurentpoirierfr/basic-knowledge/tree/main/exemples/evolution-api) décode chaque réponse avec la structure du client de la version 1 :

```go
type Commande struct {
	ID           string `json:"id"`
	Statut       string `json:"statut"`
	MontantCents int    `json:"montant_centimes"`
	Livraison    string `json:"livraison"`
}
```

```text
=== 1. ajouter un champ (compatible)
réponse         : {"id":"c42","statut":"PAYEE","montant_centimes":3990,"livraison":"Lyon","devise":"EUR"}
client tolérant : 3990 centimes, payée, livraison « Lyon »
client strict   : ERREUR : unknown field "devise"

=== 2. retirer un champ (incompatible, silencieux)
réponse         : {"id":"c42","statut":"PAYEE","montant_centimes":3990}
client tolérant : 3990 centimes, payée, livraison «  »
client strict   : 3990 centimes, payée, livraison «  »

=== 3. renommer un champ (incompatible, silencieux)
réponse         : {"id":"c42","statut":"PAYEE","montant":3990,"livraison":"Lyon"}
client tolérant : 0 centimes, payée, livraison « Lyon »
client strict   : ERREUR : unknown field "montant"

=== 5. ajouter une valeur à une énumération (incompatible pour qui énumère)
réponse         : {"id":"c42","statut":"REMBOURSEE","montant_centimes":3990,"livraison":"Lyon"}
client tolérant : 3990 centimes, « REMBOURSEE » : statut inconnu, livraison « Lyon »

=== 6. changer le sens d'un champ (incompatible, invisible)
réponse         : {"id":"c42","statut":"PAYEE","montant_centimes":39,"livraison":"Lyon"}
client tolérant : 39 centimes, payée, livraison « Lyon »
```

Changer le type de `montant_centimes` (une chaîne `"39.90"` au lieu d'un entier) fait échouer les deux clients au décodage. Sortie complète : [`resultats.txt`](https://github.com/laurentpoirierfr/basic-knowledge/blob/main/exemples/evolution-api/resultats.txt).

## Compatible ou non

| Changement | Rétrocompatible ? |
|---|---|
| Ajouter un champ à une réponse | oui, pour un lecteur tolérant |
| Ajouter un champ **facultatif** à une requête | oui |
| Ajouter une route, une méthode, un type de message | oui |
| Ajouter un champ **obligatoire** à une requête | non : les anciens clients ne l'envoient pas |
| Retirer ou renommer un champ | non, souvent en silence |
| Changer le type d'un champ | non |
| Rendre obligatoire un champ facultatif | non |
| Ajouter une valeur à une énumération | à prévoir : non pour un client qui les énumère toutes |
| Changer le sens, l'unité ou le format d'un champ | non, et rien ne le signale |
| Changer un code de réponse ou d'erreur | non : les clients branchent dessus ([chapitre II.5](../../erreurs-api/codes-http/)) |

Le dernier groupe est le plus dangereux. Le type ne change pas, le nom non plus : seul le **sens** change, et ni le client ni les tests de format ne peuvent le voir. Un nouveau sens mérite un nouveau nom : `montant_euros` à côté de `montant_centimes`, jamais à sa place.

## Le lecteur tolérant

Le client strict a l'air plus sûr : il refuse ce qu'il ne comprend pas. En réalité, il rend **toute** évolution du serveur incompatible, même l'ajout d'un champ. Le principe du **lecteur tolérant** (*tolerant reader*) est l'inverse :

- **ignorer les champs inconnus**, ce que fait `encoding/json` par défaut ;
- **ne lire que les champs dont on a besoin**, sans exiger les autres ;
- **traiter une valeur d'énumération inconnue** comme un cas prévu (« statut inconnu », afficher le libellé brut), jamais comme une panique ;
- **ne pas dépendre de l'ordre** des champs ni des éléments d'une liste non triée.

La tolérance a une limite : elle masque aussi les changements cassants, comme le renommage qui donne 0 centime. Elle ne remplace pas la discipline du serveur, objet de la [page suivante](../changer/) : ne jamais retirer, renommer ni changer le sens d'un champ sans procédure.

> [!NOTE]
> Le strict a sa place **à l'entrée du serveur** : une requête avec un champ inconnu révèle souvent une faute de frappe du client (`montant_centime`). Le serveur peut la refuser avec une erreur claire. Tolérant en lecture des réponses, strict en validation des requêtes.
