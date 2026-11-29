---
title: "II.1.2 Rendre une opération idempotente"
weight: 2
aliases:
  - /docs/idempotence/cle/
---

# II.1.2 Rendre une opération idempotente

Il existe trois moyens, du plus simple au plus général : écrire des opérations naturellement idempotentes, accompagner les requêtes d'une clé d'idempotence, et dédupliquer les messages reçus.

## L'idempotence naturelle

Certaines opérations sont idempotentes par leur forme.

| Opération | Idempotente ? | Pourquoi |
|---|---|---|
| `UPDATE commande SET statut = 'PAYEE' WHERE id = $1` | oui | Elle fixe une valeur absolue. |
| `UPDATE produit SET stock = stock - 1 WHERE id = $1` | **non** | Chaque exécution retire un article de plus. |
| `INSERT INTO commande … VALUES (…)` avec une clé générée par la base | **non** | Chaque exécution crée une ligne. |
| `INSERT INTO commande (id, …) VALUES ($1, …) ON CONFLICT (id) DO NOTHING` | oui | La seconde exécution ne trouve rien à faire. |

La deuxième ligne mérite attention. Le décrément atomique `stock = stock - 1` était le bon remède à la concurrence au [chapitre I.3](../../../donnees/transactions/isolation/) ; il n'est pas idempotent pour autant. **Concurrence et rejeu sont deux problèmes distincts**, et une même opération doit souvent être protégée contre les deux.

La dernière ligne montre la voie la plus simple : **laisser le client choisir l'identifiant.** C'est ce que permet un UUID v7 généré côté client, vu au [chapitre I.2](../../../donnees/choix-cle/formats/). Le client crée l'identifiant de la commande, l'envoie avec sa requête, et la renvoie à l'identique en cas de rejeu. Le serveur voit deux fois le même identifiant et ne crée qu'une commande. En REST, cela revient à remplacer `POST /commandes` par `PUT /commandes/{id}`, idempotent par définition.

## La clé d'idempotence

Quand l'opération ne crée pas simplement une ressource identifiée (un paiement qui débite, une commande qui décrémente des stocks), on ajoute à la requête une **clé d'idempotence** : un identifiant unique, généré par le client pour cette intention, et renvoyé à l'identique à chaque rejeu.

```http
POST /paiements HTTP/1.1
Idempotency-Key: 0193a1c4-6f2e-7c3a-9b1d-5e8f2a7c4d10
Content-Type: application/json

{"panier": [{"produit": 1, "prix": 39.90, "quantite": 1}]}
```

L'en-tête `Idempotency-Key` est en cours de normalisation à l'IETF, et les grands prestataires de paiement l'utilisent déjà. Le serveur enregistre chaque clé avec l'empreinte de la requête et la réponse qu'il a donnée.

```sql
CREATE TABLE cle_idempotence (
  client_id  int         NOT NULL,
  cle        text        NOT NULL,
  empreinte  bytea       NOT NULL,      -- empreinte du corps de la requête
  reponse    jsonb,                     -- réponse renvoyée la première fois
  cree_le    timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (client_id, cle)
);
```

![Algorithme de la clé d'idempotence : réserver la clé ; si elle est nouvelle, créer la commande, enregistrer la réponse et valider dans une seule transaction ; si elle est connue et que la requête est identique, renvoyer la réponse enregistrée ; sinon répondre 422](algorithme.svg)

Le cœur du traitement tient en quelques lignes :

```sql
-- Dans la transaction qui traite le paiement
INSERT INTO cle_idempotence (client_id, cle, empreinte)
VALUES ($client, $cle, sha256($corps))
ON CONFLICT DO NOTHING;
-- 1 ligne insérée : première fois, on traite normalement,
--                   puis UPDATE cle_idempotence SET reponse = … avant le COMMIT.
-- 0 ligne insérée : clé déjà connue, on relit la réponse enregistrée.
```

Trois choix font que ce mécanisme tient.

- **La clé est enregistrée dans la même transaction que la commande.** Elles sont validées ensemble ou pas du tout : il ne peut pas exister de clé sans commande, ni de commande sans clé.
- **La contrainte de clé primaire arbitre la concurrence.** Si deux requêtes portant la même clé arrivent en même temps (un double clic), la seconde attend que la première valide, puis trouve la clé : c'est le comportement de `UNIQUE` vu au chapitre I.3.
- **L'empreinte détecte les erreurs du client.** La même clé avec un autre panier n'est pas un rejeu mais un bogue. Le serveur répond `422` au lieu de renvoyer une réponse qui ne correspond pas.

### La démonstration

Le script [`demo.sh`](demo.sh) rejoue le paiement sur PostgreSQL 18 avec [`demo.sql`](demo.sql). Le traitement serveur est une fonction appelée par deux sessions, comme deux requêtes HTTP. Sortie complète : [`resultats.txt`](resultats.txt).

| Scénario | Premier appel | Second appel | Commandes créées |
|---|---|---|---|
| 1. Réponse perdue, rejeu **sans clé** | `201`, commande 1 | `201`, commande 2 | ❌ 2 |
| 2. Réponse perdue, rejeu **avec clé** | `201`, commande 1 | `201`, commande 1, `"rejeu": true` | ✅ 1 |
| 3. Double clic simultané **sans clé** | `201`, commande 1 | `201`, commande 2 | ❌ 2 |
| 4. Double clic simultané **avec clé** | `201`, commande 1 | attend, puis `201`, commande 1, `"rejeu": true` | ✅ 1 |
| 5. Même clé, **autre panier** | `201`, commande 1 | `422`, clé déjà utilisée | ✅ 1 |

Dans le scénario 4, la seconde requête arrive pendant que la première est encore en cours. Elle attend sur la contrainte de clé primaire, puis renvoie la réponse de la première, sans créer de commande.

### Quand le traitement appelle un service externe

L'exemple tient en une transaction parce que tout se passe dans la base. Un vrai paiement appelle une banque, et le [chapitre I.3](../../../donnees/transactions/acid/) a montré qu'on ne garde pas une transaction ouverte pendant un appel externe. Le traitement se découpe alors en trois temps.

1. **Réserver la clé**, avec un statut `en_cours`, et valider aussitôt. Une requête concurrente qui trouve la clé `en_cours` reçoit `409 Conflict` et réessaiera plus tard.
2. **Appeler la banque en lui transmettant une clé d'idempotence**, dérivée de la nôtre. Si l'appel est rejoué, la banque ne débite pas deux fois : l'idempotence se propage d'un service à l'autre.
3. **Enregistrer le résultat** dans une seconde transaction : la commande, la réponse, et le statut `terminee`.

Si le serveur tombe entre les étapes 2 et 3, la clé reste `en_cours`. Un traitement de reprise interroge la banque avec la même clé et termine le travail. Chaque étape peut donc être rejouée sans dommage.

### Durée de vie et portée des clés

- **La clé appartient au client.** La clé primaire `(client_id, cle)` empêche un client de tomber, par hasard ou non, sur la clé d'un autre.
- **Elle est générée une fois par intention**, au moment où l'écran de paiement s'affiche, et pas à chaque envoi. Une clé régénérée à chaque tentative ne protège de rien.
- **Elle expire.** On conserve les clés quelques heures à quelques jours, plus longtemps que la durée maximale des rejeux, puis on les purge, par exemple avec pg_cron ([annexe A](../../../annexes/postgresql/polyvalence/)).

## Dédupliquer les messages

Une file de messages livre « au moins une fois » : le consommateur doit s'attendre à recevoir deux fois le même message. Le remède est le même que pour la clé d'idempotence, avec l'identifiant du message comme clé :

```sql
CREATE TABLE message_traite (
  message_id  uuid PRIMARY KEY,
  traite_le   timestamptz NOT NULL DEFAULT now()
);

-- Dans la transaction qui applique l'effet du message
INSERT INTO message_traite (message_id) VALUES ($1) ON CONFLICT DO NOTHING;
-- 0 ligne insérée : déjà traité, on accuse réception sans rien refaire
```

Livraison au moins une fois, plus déduplication dans la même transaction que l'effet : le résultat se comporte comme une livraison **exactement une fois**. C'est le principe sur lequel repose le pattern outbox du [chapitre II.2](../../outbox/).
