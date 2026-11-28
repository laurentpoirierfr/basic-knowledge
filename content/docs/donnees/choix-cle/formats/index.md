---
title: "I.2.2 Les formats de clé technique"
weight: 2
aliases:
  - /docs/choix-cle/formats/
---

# I.2.2 Les formats de clé technique

Une clé technique ne signifie rien pour le métier, mais son format a des conséquences. Il décide où la clé est générée, comment elle se trie, combien elle pèse, et ce qu'elle révèle à qui la voit.

![Composition binaire des formats : la séquence est un compteur de 64 bits ; Snowflake combine horodatage, machine et séquence sur 64 bits ; ObjectId combine horodatage, aléatoire et compteur sur 96 bits ; UUID v4 est aléatoire sur 122 bits ; UUID v7 et ULID commencent par 48 bits d'horodatage suivis d'aléatoire](formats.svg)

## Les formats

**Séquence** (`bigint GENERATED ALWAYS AS IDENTITY` en PostgreSQL, `AUTO_INCREMENT` en MySQL). La base distribue un compteur. C'est le format le plus compact, 8 octets, et le plus simple. En revanche, seule la base peut le générer : l'application ne connaît l'identifiant qu'après l'insertion. La séquence laisse aussi des trous (une transaction annulée consomme un numéro), ce qui interdit de s'en servir comme numérotation métier.

**UUID v4.** 122 bits aléatoires, sur 16 octets. N'importe quel programme peut le générer sans se coordonner avec personne, et la probabilité de collision est négligeable. Il ne révèle rien. Mais il n'a aucun ordre : deux UUID créés à une seconde d'écart n'ont rien en commun.

**UUID v7** (RFC 9562, 2024). Les 48 premiers bits sont l'heure en millisecondes, le reste est aléatoire. Il garde les avantages de l'UUID v4 (génération partout, 16 octets, même type `uuid` en base) et ajoute l'ordre chronologique : un UUID v7 créé plus tard est plus grand. PostgreSQL 18 le génère avec `uuidv7()`. Pour les versions antérieures, la plupart des langages ont une bibliothèque.

**ULID.** Même principe que l'UUID v7 (48 bits d'heure, 80 bits aléatoires), antérieur à la norme. Il s'écrit sur 26 caractères en base 32 (`01JDQ6Z5N3XKTGV8C9W2HMB4RE`), plus court qu'un UUID en texte. Il tient dans une colonne `uuid` si on le convertit. Pour un nouveau projet, l'UUID v7 fait la même chose et il est normalisé.

**Snowflake** (inventé chez Twitter). 64 bits : 41 bits d'heure, 10 bits d'identifiant de machine, 12 bits de séquence. Il tient dans un `bigint` et reste ordonné, mais chaque générateur doit recevoir un numéro de machine unique, ce qui demande une coordination.

**ObjectId** (MongoDB). 12 octets : 4 octets d'heure en secondes, 5 octets aléatoires propres au processus, 3 octets de compteur. C'est la clé par défaut de `_id`, générée par le pilote côté application.

## Comparaison

| Format | Taille | Ordonné | Généré par | Révèle |
|---|---|---|---|---|
| Séquence `bigint` | 8 octets | Oui, strictement | La base | Le volume et le rythme de création |
| Snowflake | 8 octets | Oui | L'application, avec un numéro de machine | L'heure de création |
| ObjectId | 12 octets | Oui, à la seconde | Le pilote MongoDB | L'heure de création |
| UUID v4 | 16 octets | Non | N'importe qui | Rien |
| UUID v7 | 16 octets | Oui, à la milliseconde | N'importe qui | L'heure de création |
| ULID | 16 octets | Oui, à la milliseconde | N'importe qui | L'heure de création |
| UUID en `text` | 37 octets | Selon la version | N'importe qui | Selon la version |

La dernière ligne n'est pas un format, mais une erreur fréquente : stocker un UUID dans une colonne `text` ou `varchar(36)`. Il occupe alors plus du double de place, et chaque comparaison passe par les règles de tri de la langue (la *collation*) au lieu de comparer des octets. La [page suivante](../lecture-recherche/) en mesure le coût.

## Où la clé est générée

Une clé générée par l'application, et non par la base, change la façon d'écrire.

- **Créer un tout et ses parties en une fois.** L'application connaît l'identifiant de la commande avant l'insertion. Elle peut construire les lignes, publier un événement ou appeler un autre service sans attendre le retour de la base.
- **Rendre une création idempotente.** Si le client génère l'identifiant et que sa requête est rejouée après une coupure réseau, le serveur reconnaît l'identifiant et ne crée pas de doublon.
- **Fusionner des bases.** Deux bases qui numérotent avec des séquences produisent les mêmes identifiants. Deux bases qui génèrent des UUID, non.

Une séquence oblige à attendre la base (`INSERT … RETURNING id`). Pour une application qui écrit dans une seule base, ce n'est pas un problème.

## Ce que la clé révèle

Une clé visible de l'extérieur, dans une URL ou dans un e-mail, est une information.

- **Une séquence révèle le volume.** Un concurrent qui passe deux commandes à un mois d'écart soustrait les deux numéros : il connaît le nombre de commandes du mois.
- **Une séquence se devine.** Si `/commandes/1042` existe, `/commandes/1041` aussi. Le contrôle d'accès doit être irréprochable, car la clé ne protège rien.
- **Un UUID v7, un ULID, un ObjectId ou un Snowflake révèlent l'heure de création.** C'est souvent sans importance. Ce l'est moins pour un compte utilisateur dont la date d'inscription est une information privée.
- **Un UUID v4 ne révèle rien.**

> [!NOTE]
> Une clé impossible à deviner n'est pas une mesure de sécurité. Elle complique la tâche d'un attaquant, mais seul le contrôle d'accès décide qui peut lire `/commandes/{id}`.

## Que choisir par défaut

- **UUID v7, dans une colonne `uuid` native.** C'est le meilleur compromis pour la plupart des systèmes : généré n'importe où, ordonné, compact, sans risque de collision.
- **Séquence `bigint`** pour une base unique, qui n'expose pas ses identifiants et qui cherche la compacité maximale.
- **UUID v4** quand l'heure de création ne doit pas fuir, ou dans les bases distribuées qui répartissent les données par plages de clés. La page suivante explique pourquoi l'ordre y devient un défaut.
