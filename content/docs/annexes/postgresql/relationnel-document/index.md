---
title: "A.2 Relationnel et document"
weight: 2
aliases:
  - /docs/postgresql/relationnel-document/
---

# A.2 Relationnel et document dans la même base

Le [chapitre I.1](../../../donnees/composition-agregation/stockage/) a opposé deux façons de stocker une commande : des tables reliées par des clés étrangères, ou un document qui imbrique ses lignes. PostgreSQL permet les deux dans la même base, et même dans la même table, grâce au type `jsonb`.

## Le type `jsonb`

PostgreSQL a deux types pour le JSON :

- `json` garde le texte tel quel, espaces et ordre des clés compris ;
- `jsonb` le décompose dans un format binaire : les clés sont triées et dédoublonnées, et la donnée s'indexe et s'interroge vite.

On utilise `jsonb` dans presque tous les cas.

## Le cas typique : des caractéristiques qui varient

Un moulin a un type de meule et une capacité. Un filtre a une taille et un nombre d'unités. Une cafetière a une contenance. Créer une colonne par caractéristique donnerait une table de cinquante colonnes, presque toutes vides. Les caractéristiques vont donc dans un document, et le reste du produit reste relationnel :

```sql
CREATE TABLE produit (
  id               bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  libelle          text   NOT NULL,
  prix             numeric(10,2) NOT NULL,
  caracteristiques jsonb  NOT NULL DEFAULT '{}'
    CHECK (jsonb_typeof(caracteristiques) = 'object')
);

INSERT INTO produit (libelle, prix, caracteristiques) VALUES
  ('Moulin à café manuel',     39.90, '{"meule": "céramique", "electrique": false, "capacite_g": 30}'),
  ('Moulin à café électrique', 129.00, '{"meule": "acier", "electrique": true, "puissance_w": 150}'),
  ('Filtres papier n°4',        4.50, '{"taille": "4", "quantite": 100}');

CREATE INDEX produit_caracteristiques_gin
  ON produit USING gin (caracteristiques jsonb_path_ops);
```

L'index GIN sert les recherches par contenance (`@>`) dans tout le document. Sur 200 000 produits, PostgreSQL l'utilise comme pour une colonne ordinaire :

```text
SELECT id, libelle FROM produit WHERE caracteristiques @> '{"meule": "céramique"}';

 Bitmap Heap Scan on produit
   Recheck Cond: (caracteristiques @> '{"meule": "céramique"}'::jsonb)
   ->  Bitmap Index Scan on produit_caracteristiques_gin
```

Le langage de chemin SQL/JSON permet des conditions plus riches :

```sql
SELECT libelle FROM produit
WHERE caracteristiques @@ '$.puissance_w > 100';
--  Moulin à café électrique
```

## Un document imbriqué, relu comme une table

Une commande peut aussi être stockée entière, avec ses lignes, comme dans une base document. `JSON_TABLE` (norme SQL, PostgreSQL 17 et plus) la déplie en lignes, et ces lignes se joignent aux tables :

```sql
SELECT l.libelle, l.prix_unitaire AS prix_paye, p.prix AS prix_actuel
FROM commande_doc c,
     JSON_TABLE(c.doc, '$.lignes[*]' COLUMNS (
       produit_id    bigint        PATH '$.produitId',
       libelle       text          PATH '$.libelle',
       prix_unitaire numeric(10,2) PATH '$.prixUnitaire'
     )) AS l
JOIN produit p ON p.id = l.produit_id;
```

```text
       libelle        | prix_paye | prix_actuel
----------------------+-----------+-------------
 Moulin à café manuel |     39.90 |       42.00
 Filtres papier n°4   |      4.50 |        4.50
```

C'est exactement la copie volontaire du prix vue au chapitre I.1 : le document garde le prix payé, la table donne le prix actuel, et une seule requête compare les deux. Une base document seule ne ferait pas cette jointure ; une base relationnelle sans `jsonb` demanderait une table de plus.

Ces résultats viennent de la démonstration de la [page A.3](../polyvalence/).

## Comment répartir les données

| Mettre en colonnes | Mettre en `jsonb` |
|---|---|
| Ce qu'on filtre, trie ou joint souvent | Ce qui varie d'une ligne à l'autre |
| Ce qui porte une contrainte (`UNIQUE`, clé étrangère, `CHECK`) | Ce qu'on lit et écrit d'un bloc |
| Ce dont l'optimiseur doit connaître la distribution | Ce qui vient d'un système externe, au format qu'il impose |
| Les montants, les dates, les identifiants | Les caractéristiques, les préférences, les métadonnées |

La règle de base : **un cœur relationnel, et du `jsonb` pour ce qui varie**. Un attribut du document qui devient central (on le filtre partout, on veut une contrainte dessus) peut toujours être promu en colonne, au besoin par une colonne générée :

```sql
ALTER TABLE produit ADD COLUMN electrique boolean
  GENERATED ALWAYS AS ((caracteristiques->>'electrique')::boolean) STORED;
```

## Les limites de `jsonb`

- **Une modification réécrit toute la ligne.** Changer une clé d'un document de 100 Ko écrit à nouveau les 100 Ko : c'est le fonctionnement du MVCC vu au [chapitre I.3](../../../donnees/transactions/isolation/). Les gros documents souvent modifiés coûtent cher.
- **L'optimiseur voit mal l'intérieur des documents.** Il n'a pas de statistiques par clé, et ses estimations y sont plus grossières que sur des colonnes.
- **Le schéma n'est pas vérifié.** Rien n'empêche d'écrire `"electrique": "oui"` dans un produit et `true` dans un autre. Il faut des contraintes `CHECK`, ou une validation par l'application.
- **Pas de clé étrangère vers l'intérieur d'un document.** Le `produitId` d'une ligne imbriquée n'est vérifié par rien, comme dans toute base document.

Un exemple complet, avec une table qui ne contient qu'un document, ses index et ses requêtes, puis le code Go généré par sqlc : [page A.5](../jsonb/) et [page A.6](../jsonb-go/).
