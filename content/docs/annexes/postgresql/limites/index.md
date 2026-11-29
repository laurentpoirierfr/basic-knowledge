---
title: "A.4 Limites"
weight: 4
aliases:
  - /docs/postgresql/limites/
---

# A.4 Limites, et quand choisir autre chose

PostgreSQL est un excellent choix par défaut, pas une réponse universelle. Le connaître, c'est aussi savoir où il peine.

## Ce qui demande de l'attention

- **Un seul serveur écrit.** Un cluster PostgreSQL a un serveur principal qui reçoit toutes les écritures, et des réplicas qui servent les lectures. On augmente les écritures en grossissant la machine, pas en ajoutant des serveurs. Une machine moderne va très loin, mais la limite existe. L'extension Citus répartit les données sur plusieurs nœuds, au prix d'une architecture plus complexe.
- **Un processus par connexion.** Chaque connexion coûte plusieurs mégaoctets de mémoire. Des milliers de connexions directes épuisent le serveur : il faut un pool, dans l'application et souvent devant la base (PgBouncer).
- **Le nettoyage des anciennes versions.** Le MVCC conserve les anciennes versions des lignes modifiées, jusqu'à ce que `VACUUM` les récupère. Il fonctionne seul (*autovacuum*), mais une table très modifiée ou une transaction restée ouverte des heures le bloque : la table gonfle et ralentit. À surveiller.
- **Les montées de version majeure.** Passer de la version 17 à 18 demande `pg_upgrade` ou une réplication logique. C'est une opération planifiée, pas une mise à jour transparente.
- **Les mises à jour coûtent plus qu'ailleurs.** Modifier une ligne en écrit une nouvelle version complète, et met à jour ses index. Les tables très souvent modifiées, avec beaucoup d'index, en souffrent.

## Quand un autre outil se justifie

| Besoin | Signe que PostgreSQL ne suffit plus | Outil adapté |
|---|---|---|
| Analyse de gros volumes | Des agrégations sur des centaines de millions de lignes prennent des minutes | Base en colonnes : ClickHouse, DuckDB |
| Recherche avancée | Facettes, correction orthographique, réglage fin de la pertinence, plusieurs langues mêlées | Elasticsearch, OpenSearch |
| Flux d'événements | Des milliers de messages par seconde, plusieurs consommateurs qui relisent l'historique | Kafka, Redpanda, NATS JetStream |
| Cache de latence | Des réponses en moins d'une milliseconde, des données jetables | Redis, Valkey |
| Écritures massives distribuées | Plus d'écritures qu'un seul serveur n'en absorbe, sur plusieurs régions | Citus, CockroachDB, Cassandra |

Ces outils ne remplacent pas PostgreSQL : ils s'ajoutent à lui. La donnée de référence reste dans PostgreSQL, et l'outil spécialisé en reçoit une copie, synchronisée par des événements. Cette synchronisation a un coût : un système de plus à exploiter, et une copie qui peut être en retard. C'est le sujet des chapitres sur l'outbox ([II.2](../../../echanges/outbox/)) et la cohérence à terme ([III.1](../../../architecture/coherence/)).

## La règle de l'équipe

1. **Commencer avec PostgreSQL**, y compris pour le document, la recherche ou la file de tâches.
2. **Mesurer** quand un usage devient lent ou coûteux, comme au [chapitre I.2](../../../donnees/choix-cle/lecture-recherche/).
3. **Sortir cet usage seul** vers un outil spécialisé, quand la mesure le justifie et que l'équipe peut l'exploiter.

Ajouter un outil plus tard est facile ; en retirer un qui s'est installé partout l'est beaucoup moins.
