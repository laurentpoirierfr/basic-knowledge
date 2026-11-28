---
title: "I.5.3 Mesurer avant de dénormaliser"
weight: 3
---

# I.5.3 Mesurer avant de dénormaliser

Une dénormalisation se paie à chaque écriture, ou en fraîcheur, et toujours en complexité. Elle ne se justifie que si la lecture est réellement trop lente. Cette page mesure les trois variantes du tableau de bord des ventes, puis donne une démarche pour décider.

## Le banc d'essai

Le script [`bench.sh`](bench.sh) lance PostgreSQL 18 dans un conteneur et exécute [`bench.sql`](bench.sql), en un peu moins d'une minute. Les données : 20 catégories, 2 000 produits, 50 000 clients, 500 000 commandes sur un an, soit 1,54 million de lignes de commande (253 Mo avec les index).

La requête mesurée calcule le chiffre d'affaires par catégorie sur les trente derniers jours. Chaque lecture est exécutée cinq fois, et la meilleure durée est retenue : les données sont alors en mémoire, ce qui correspond à une base bien dimensionnée.

| Variante | Opération | Durée |
|---|---|---|
| A. Modèle normalisé | lecture du tableau de bord | 86,5 ms |
| B. Vue matérialisée | lecture du tableau de bord | 0,3 ms |
| B. Vue matérialisée | rafraîchissement complet | 1 170 ms |
| B. Vue matérialisée | rafraîchissement `CONCURRENTLY` | 1 232 ms |
| A. Modèle normalisé | écriture de 20 000 lignes | 410 ms |
| C. Déclencheur | écriture de 20 000 lignes | 1 363 ms |
| C. Déclencheur | lecture du tableau de bord | 0,4 ms |

Et l'exactitude, après 40 000 nouvelles lignes de commande :

| | Total sur 30 jours |
|---|---|
| Modèle normalisé | 26 562 386,38 € |
| Vue matérialisée, avant rafraîchissement | 26 162 386,38 € (400 000 € de moins) |
| Vue matérialisée, après rafraîchissement | 26 562 386,38 € |
| Table de synthèse par déclencheur | 26 562 386,38 € |

La sortie complète est dans [`resultats.txt`](resultats.txt). Les durées varient d'un passage à l'autre et d'une machine à l'autre ; les ordres de grandeur, eux, restent.

## Ce que disent les chiffres

- **Les copies lisent plus de 200 fois plus vite.** La vue matérialisée ne contient que 7 320 lignes (776 Ko), une par jour et par catégorie, contre 1,5 million de lignes à joindre.
- **Le déclencheur multiplie le coût des écritures par 3,3.** Chaque ligne insérée déclenche une lecture de la commande et du produit, puis la mise à jour d'une ligne de synthèse.
- **La vue matérialisée ne coûte rien aux écritures, mais elle ment entre deux rafraîchissements.** Son retard n'est pas une erreur : c'est sa nature, et il doit être affiché comme tel.
- **86 ms, c'est peut-être assez.** Un tableau de bord ouvert vingt fois par jour par la direction n'a aucune raison d'être dénormalisé. Le même calcul affiché sur chaque page du site, à chaque visite, en a une.

## La démarche

1. **Partir du modèle normalisé.** C'est la source de vérité, et le seul modèle qui ne peut pas se contredire.
2. **Mesurer la requête réelle**, avec des volumes réalistes, et lire son plan : `EXPLAIN (ANALYZE, BUFFERS)`.
3. **Essayer d'abord un index.** Un index sur `commande (passee_le)`, ou un index couvrant qui évite de lire la table, suffit souvent. C'est le sujet du chapitre sur les index.
4. **Choisir la copie la plus simple qui tient l'exigence.** Une colonne générée si c'est possible. Une vue matérialisée si un retard est acceptable. Un déclencheur si la copie doit être exacte et que les écritures peuvent payer. Une projection si la lecture doit sortir de la base.
5. **Écrire la règle de fraîcheur**, et la montrer à l'utilisateur quand elle n'est pas immédiate : « données arrêtées à 14 h ».
6. **Garder un moyen de reconstruire la copie** depuis la source, et vérifier de temps en temps qu'elles concordent, comme le fait la requête de cohérence du banc d'essai.

## Ce qu'il faut retenir du chapitre

- **Normaliser, c'est ranger chaque fait à un seul endroit.** La clé, toute la clé, rien que la clé.
- **Une copie datée n'est pas une redondance.** Le prix payé et le prix actuel sont deux faits.
- **Dénormaliser, c'est ajouter une copie dérivée**, dont on connaît la source, le mécanisme de mise à jour et le retard.
- **Les copies ne sont pas gratuites** : le déclencheur fait payer les écritures, la vue matérialisée fait payer la fraîcheur, la projection fait payer la complexité.
- **On mesure avant de dénormaliser**, et on essaie un index d'abord.
