---
title: "I.2.3 Lecture et recherche"
weight: 3
aliases:
  - /docs/choix-cle/lecture-recherche/
---

# I.2.3 Conséquences sur la lecture et la recherche

Le format de la clé se voit peu sur une petite table. Il pèse quand la table grandit : la clé primaire est indexée, recopiée dans les clés étrangères, triée, comparée. Cette page mesure ce coût sur PostgreSQL, puis passe aux effets sur la pagination, la recherche par clé fonctionnelle et l'exposition des identifiants.

## Ce qui se passe dans l'index

Une clé primaire est rangée dans un index B-tree : un arbre dont les feuilles contiennent les clés triées, chacune sur une page de 8 Ko. Insérer une ligne revient à trouver la feuille où sa clé doit aller, puis à l'y écrire.

![Avec une clé croissante, toutes les insertions arrivent dans la dernière feuille ; avec une clé aléatoire, elles touchent des feuilles dispersées dans tout l'index, qui se scindent et restent à moitié vides](insertion-btree.svg)

- **Avec une clé croissante** (séquence, UUID v7), chaque nouvelle clé est la plus grande. Elle va toujours dans la dernière feuille. Une seule page est active, elle reste en mémoire, et les pages déjà pleines ne bougent plus.
- **Avec une clé aléatoire** (UUID v4), chaque nouvelle clé tombe n'importe où. Toutes les feuilles sont actives : pour insérer vite, il faut que tout l'index tienne en mémoire. Quand une feuille pleine reçoit une clé, elle se scinde en deux pages à moitié pleines. L'index grossit et se remplit moins bien.

## La mesure

Quatre tables identiques ne diffèrent que par le type de leur clé primaire : `bigint`, UUID v4, UUID v7 et UUID v4 stocké en `text`. Chacune reçoit 5 millions de lignes, par lots de 10 000 lignes validés un à un, comme le ferait une application.

![Graphique des mesures : temps d'insertion, taille de l'index de clé primaire et pages lues pour les lignes récentes, pour bigint, UUID v7, UUID v4 et UUID en texte](mesures.svg)

| Clé | Insertion | WAL écrit | Table | Index | Remplissage de l'index | 100 000 clés au hasard | 10 000 lignes récentes |
|---|---|---|---|---|---|---|---|
| `bigint` | 10,3 s | 752 Mo | 318 Mo | 107 Mo | 90 % | 129 075 pages | 180 pages |
| UUID v7 | 14,4 s | 819 Mo | 357 Mo | 150 Mo | 90 % | 144 893 pages | 199 pages |
| UUID v4 | 24,3 s | 1 056 Mo | 357 Mo | 195 Mo | 69 % | 152 272 pages | 8 503 pages |
| UUID en `text` | 58,6 s | 3 097 Mo | 475 Mo | 365 Mo | 70 % | 171 799 pages | 9 632 pages |

Les colonnes de lecture comptent les pages lues pour retrouver les lignes par leur clé, juste après un redémarrage de PostgreSQL. Le cache de la base est alors vide, donc chaque page distincte n'est lue qu'une fois.

**Ce que disent les chiffres**

- **Insertion.** L'UUID v4 met plus de deux fois plus de temps que la séquence. L'UUID v7 reste proche de la séquence, parce qu'il s'insère au même endroit qu'elle. Le texte est le plus lent : la clé est plus longue, et chaque comparaison passe par les règles de tri de la langue.
- **Journal d'écriture (WAL).** Une page modifiée pour la première fois après un point de contrôle est recopiée en entier dans le journal. Les insertions dispersées modifient beaucoup plus de pages différentes, d'où 40 % de WAL en plus pour l'UUID v4, et quatre fois plus pour le texte. Ce volume pèse sur la réplication et sur les sauvegardes.
- **Taille de l'index.** L'UUID v7 pèse 40 % de plus que la séquence, parce qu'il fait 16 octets au lieu de 8. L'UUID v4 ajoute 30 % de plus, uniquement parce que ses feuilles sont remplies à 69 % au lieu de 90 %.
- **Recherche au hasard.** Quand on cherche des clés réparties dans toute la table, tous les formats lisent à peu près le même nombre de pages. Seule la taille de l'index fait une petite différence.
- **Lignes récentes.** C'est l'écart décisif : 180 pages pour la séquence, 199 pour l'UUID v7, 8 503 pour l'UUID v4. Les lignes créées ensemble ont des clés voisines avec un format ordonné, et des clés dispersées avec l'UUID v4. Or la plupart des applications lisent surtout leurs données récentes : les commandes du jour, les derniers messages.

> [!NOTE]
> Conditions de mesure : PostgreSQL 18.7 dans un conteneur, réglages par défaut (cache partagé de 128 Mo), poste Linux avec 16 cœurs logiques et 60 Go de mémoire. Le redémarrage vide le cache de PostgreSQL mais pas celui du système, donc les durées de lecture sont optimistes ; le nombre de pages, lui, ne dépend pas du matériel. Les temps d'insertion varient d'environ 30 % d'un passage à l'autre, alors que les tailles et les pages lues restent stables. Pour reproduire la mesure : [`bench.sh`](bench.sh), [`bench.sql`](bench.sql) et [`lecture.sql`](lecture.sql).

## La taille de la clé se multiplie

L'index de clé primaire n'est que le début. La clé est recopiée partout où l'objet est référencé.

- **Chaque clé étrangère** stocke la clé de la table référencée. `ligne_commande.commande_id` occupe 16 octets par ligne avec un UUID, 8 avec une séquence, et l'index qui sert cette clé étrangère grossit d'autant.
- **Avec MySQL et InnoDB**, la table elle-même est rangée dans l'ordre de la clé primaire, et **chaque index secondaire** contient la clé primaire. Une clé aléatoire y disperse donc la table entière, pas seulement son index, et une clé large alourdit tous les index.

## Pagination

Pour parcourir une longue liste, la pagination par décalage (`OFFSET 10000 LIMIT 50`) relit et jette les 10 000 premières lignes à chaque page. La pagination par curseur repart de la dernière clé vue et ne lit que ce qu'elle renvoie :

```sql
SELECT id, numero, passee_le
FROM commande
WHERE id > $1          -- dernière clé de la page précédente
ORDER BY id
LIMIT 50;
```

Elle fonctionne avec n'importe quelle clé unique. Mais avec une clé ordonnée dans le temps (séquence, UUID v7), l'ordre des clés est aussi l'ordre chronologique : la même requête liste les commandes de la plus ancienne à la plus récente. Avec un UUID v4, l'ordre est aléatoire. Pour paginer par date, il faut alors un index sur `(passee_le, id)` et un curseur sur ces deux colonnes.

## Recherche par clé fonctionnelle

Les utilisateurs ne cherchent jamais par UUID. Ils cherchent par e-mail, par numéro de commande, par code EAN. Chaque clé fonctionnelle demande donc son propre index, adapté à la manière dont on la cherche.

```sql
-- Égalité, sans tenir compte de la casse : WHERE lower(email) = lower($1)
CREATE UNIQUE INDEX client_email_uq ON client (lower(email));

-- Préfixe : WHERE numero LIKE 'CMD-2026-%'
-- Un index ordinaire ne sert pas un LIKE quand la base utilise une collation
-- linguistique ; text_pattern_ops compare octet par octet.
CREATE INDEX commande_numero_prefixe ON commande (numero text_pattern_ops);
```

Une clé technique ne dispense pas de ces index : elle s'y ajoute. C'est le prix du compromis vu en [I.2.1](../technique-fonctionnelle/), et il est faible face à ce qu'il évite.

## Exposition des identifiants

La clé finit souvent dans une URL : `/commandes/{id}`. Ce qu'elle révèle a été vu en [I.2.2](../formats/). Deux pratiques en découlent.

- **Ne jamais compter sur la clé pour protéger une ressource.** Une séquence permet d'essayer `/commandes/1041`, `/commandes/1042`… Si le serveur oublie de vérifier que la commande appartient à l'utilisateur, tout est lisible. C'est une faille classique (référence directe non sécurisée à un objet, *IDOR*). Elle se corrige par le contrôle d'accès, pas par le format de la clé.
- **Séparer clé interne et identifiant public**, quand la clé interne est une séquence. La table garde son `bigint` pour les jointures et ajoute une colonne `uuid` unique, la seule à sortir du système. Le coût est un index de plus.

## Bases distribuées : le problème s'inverse

Les bases qui répartissent les données par **plages de clés** entre plusieurs nœuds (CockroachDB, Spanner, HBase, YugabyteDB en mode plage) découpent la table en tranches de clés consécutives. Avec une clé croissante, toutes les insertions tombent dans la dernière tranche, donc sur un seul nœud : c'est un **point chaud**, et ajouter des nœuds n'y change rien.

La localité qui rendait l'UUID v7 efficace sur un seul serveur devient ici un défaut, et l'UUID v4 redevient le bon choix. Ces bases le recommandent d'ailleurs explicitement. Les bases qui répartissent par **hachage** de la clé (DynamoDB, Cassandra) ne sont pas concernées, puisque le hachage disperse les clés quel que soit leur ordre.

## Ce qu'il faut retenir du chapitre

- **Une clé primaire technique, et les clés fonctionnelles en `UNIQUE`.** La première sert aux relations, les secondes aux humains et à la recherche.
- **UUID v7 dans une colonne `uuid` par défaut.** Il s'insère presque aussi bien qu'une séquence et se génère n'importe où.
- **UUID v4 sur une base unique : à éviter pour les grosses tables.** Les insertions sont plus lentes, l'index plus gros, et la lecture des données récentes coûte des dizaines de fois plus de pages.
- **Jamais d'UUID en `text`.**
- **Sur une base distribuée par plages, inverser le raisonnement.** Une clé aléatoire y évite le point chaud.
