---
title: "II.4.3 Déprécier et retirer"
weight: 3
---

# II.4.3 Déprécier et retirer

Retirer un champ, une route ou une version est la seule étape d'une évolution qui peut casser un client. Elle se prépare : on **annonce**, on **mesure**, puis on **retire**, à la date annoncée.

## Annoncer dans la réponse

HTTP a deux en-têtes pour cela :

```http
HTTP/1.1 200 OK
Deprecation: @1767225600
Sunset: Fri, 01 Jan 2027 00:00:00 GMT
Link: <https://api.boutique.example/docs/migration-v2>; rel="deprecation"
```

- **`Deprecation`** (RFC 9745) dit que la ressource est dépréciée, et depuis quand (ici le 1er janvier 2026, en secondes depuis 1970). Elle fonctionne encore, mais ne doit plus être utilisée par du nouveau code.
- **`Sunset`** (RFC 8594) donne la date à partir de laquelle elle cessera de répondre.
- **`Link` avec `rel="deprecation"`** pointe vers la documentation de migration.

Un client bien écrit journalise ces en-têtes, et ses développeurs les voient avant la date fatidique. En GraphQL, la directive `@deprecated(reason: "…")` sur un champ joue le même rôle, et les outils la signalent à l'écriture de la requête ; en Protobuf, l'option `[deprecated = true]`.

Pour un champ d'une réponse, qu'aucun en-tête ne peut viser, on annonce dans la documentation, le journal des changements, et directement aux équipes clientes.

## Mesurer avant de retirer

La date de retrait n'est pas une décision unilatérale : on retire quand plus personne n'utilise, ou quand la date annoncée est passée et que les derniers utilisateurs sont prévenus. Il faut donc **mesurer** :

- **qui appelle** la route dépréciée : un identifiant de client dans chaque requête (jeton, clé d'API, `User-Agent` explicite) permet de savoir qui prévenir ;
- **combien**, et la tendance : un compteur par route et par version, dans les métriques ;
- **pour un champ**, si le serveur ne peut pas savoir qui le lit, une version de l'API qui ne l'expose plus, et la mesure des appels à l'ancienne version.

Une application mobile complique la mesure : des versions anciennes restent installées longtemps. On fixe une version minimale, au-dessous de laquelle l'application demande à l'utilisateur de se mettre à jour.

## Faire vérifier le contrat par l'intégration continue

Les changements cassants les plus fréquents sont involontaires : un champ renommé par un remaniement de code, un type changé par une nouvelle bibliothèque. Des outils les repèrent avant le déploiement :

| Outil | Ce qu'il compare |
|---|---|
| `oasdiff` | deux versions d'une description OpenAPI, et signale les changements cassants |
| `buf breaking` | deux versions d'un contrat Protobuf |
| Pact (contrats pilotés par le consommateur) | les attentes enregistrées par chaque client, rejouées contre le serveur |

Les deux premiers vérifient le **format** : un champ retiré, un type changé. Le troisième vérifie les **attentes réelles** des clients : il sait qu'un client lit `montant_centimes`, et échoue si le serveur cesse de l'envoyer. Aucun ne détecte un changement de **sens**, comme des euros à la place de centimes : seul un nouveau nom de champ protège de celui-là.

## Ce qu'il faut retenir du chapitre

- **Les clients ne se mettent pas à jour avec le serveur.** Une réponse doit rester lisible par les anciens clients ; un événement, par les anciens et les nouveaux consommateurs.
- **Ajouter est compatible, retirer, renommer ou changer de sens ne l'est pas**, et ces changements cassent souvent en silence.
- **Lecteur tolérant pour les réponses** : ignorer l'inconnu, ne lire que l'utile, prévoir les valeurs d'énumération inconnues.
- **Élargir puis restreindre** : ajouter à côté, faire migrer, déprécier, et ne retirer qu'après mesure.
- **Annoncer avec `Deprecation` et `Sunset`, et faire vérifier les contrats en intégration continue** ; un nouveau sens mérite toujours un nouveau nom.
