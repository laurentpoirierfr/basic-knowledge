---
title: "II.4.2 Changer sans casser"
weight: 2
---

# II.4.2 Changer sans casser

La règle : **ne jamais modifier ce qu'un client utilise ; ajouter à côté, puis retirer l'ancien quand plus personne ne s'en sert.** Elle porte un nom : élargir puis restreindre (*expand / contract*, ou *parallel change*).

## Élargir puis restreindre

L'équipe veut remplacer `montant` (en euros, avec des décimales) par `montant_centimes` (un entier, comme le recommande le [chapitre I.7](../../../donnees/temps-argent/argent/)).

![Élargir puis restreindre : écrire les deux champs, faire migrer les clients, déprécier l'ancien, puis le retirer](expand-contract.svg)

1. **Élargir.** Le serveur écrit les deux champs. Rien ne casse : les anciens clients lisent `montant`, que le serveur fournit toujours.
2. **Migrer.** Les clients passent à `montant_centimes`, chacun à son rythme. Pour une application mobile, cela prend des mois : il faut attendre que les anciennes versions disparaissent des téléphones.
3. **Déprécier.** Le serveur annonce que `montant` va disparaître, et à quelle date ([page suivante](../deprecier/)).
4. **Restreindre.** Quand la mesure montre que plus personne ne lit `montant`, le serveur cesse de l'écrire.

Le même procédé vaut pour une colonne de base de données : ajouter la colonne, écrire dans les deux, faire lire la nouvelle, supprimer l'ancienne. Chaque étape est un déploiement distinct, qui peut être annulé.

## Versionner une API HTTP

Quand un changement cassant est inévitable (une ressource repensée), on publie une **nouvelle version** de l'API, et l'ancienne reste servie le temps de la migration. Trois façons de désigner la version :

| Où | Exemple | En pratique |
|---|---|---|
| Dans le chemin | `GET /v2/commandes/c42` | la plus visible et la plus simple à router, à mettre en cache et à journaliser |
| Dans un en-tête | `Api-Version: 2026-11-01` | URL stables ; la version datée dit quand le contrat a été figé |
| Dans le type de média | `Accept: application/vnd.boutique.v2+json` | la plus conforme à HTTP, la moins pratique à tester |

Le choix compte moins que deux règles :

- **Une version majeure seulement pour un changement cassant.** Les ajouts compatibles se font dans la version en cours, sans nouveau numéro.
- **Le moins de versions possible en parallèle.** Chaque version servie est du code à maintenir, tester et sécuriser.

## Faire évoluer un message Protobuf

Le [chapitre I.1](../../../donnees/composition-agregation/exposition/) a montré un contrat gRPC. En Protobuf, ce sont les **numéros de champ** qui circulent, pas les noms :

```protobuf
message Commande {
  string id = 1;
  StatutCommande statut = 2;
  reserved 3;                   // ancien champ montant, retiré
  reserved "montant";
  int64 montant_centimes = 4;   // nouveau champ, nouveau numéro
  string livraison = 5;
}
```

- **Ajouter un champ avec un nouveau numéro** est compatible dans les deux sens : un ancien lecteur ignore le numéro qu'il ne connaît pas.
- **Ne jamais réutiliser un numéro** : un ancien client lirait le nouveau champ comme l'ancien, avec un autre sens. On réserve le numéro et le nom d'un champ retiré (`reserved`).
- **Renommer un champ** ne casse pas les échanges binaires, mais casse le code généré et la représentation JSON.
- L'outil `buf breaking` compare le contrat à sa version précédente et refuse les changements cassants, en intégration continue.

## Faire évoluer un événement

Un événement publié par l'outbox ([chapitre II.2](../../outbox/)) est lu par des consommateurs qu'on ne connaît pas toujours, et parfois **relu des mois plus tard** depuis un historique. Il doit rester lisible par les anciens lecteurs et par les nouveaux.

- **Ajouter des champs** suffit dans la plupart des cas, avec des lecteurs tolérants.
- **Pour un changement cassant, publier un nouveau type** : `CommandePayee.v2` à côté de `CommandePayee`, pendant la migration des consommateurs. L'outbox peut écrire les deux.
- **Porter la version dans l'enveloppe** de l'événement (`"type": "CommandePayee", "version": 2`), pour qu'un consommateur sache ce qu'il lit.
- **Convertir à la lecture** (*upcasting*) : un consommateur qui relit l'historique convertit les anciennes versions en la nouvelle, au lieu de gérer toutes les versions partout.

La [page suivante](../deprecier/) traite de la dernière étape : retirer ce qui est ancien, sans surprendre personne.
