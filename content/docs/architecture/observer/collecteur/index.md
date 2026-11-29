---
title: "III.7.3 Le collecteur"
weight: 3
---

# III.7.3 Le collecteur

Les services pourraient envoyer leurs signaux directement à chaque outil. Le **collecteur OpenTelemetry** se place entre eux : un programme qui reçoit la télémétrie, la traite, et la réexpédie.

![Le collecteur OpenTelemetry : les services lui envoient leurs signaux en OTLP ; un récepteur, des traitements (filtrer, masquer, regrouper) et des exportateurs vers les outils de traces, de métriques et de journaux](pipeline.svg)

## Récepteurs, traitements, exportateurs

La configuration décrit des **pipelines**, un par signal, chacun fait de trois sortes de composants. Extrait de [`exemples/observer/collecteur.yaml`](https://github.com/laurentpoirierfr/basic-knowledge/blob/main/exemples/observer/collecteur.yaml) :

```yaml
receivers:
  otlp:
    protocols:
      grpc:
        endpoint: 0.0.0.0:4317

processors:
  # Ne pas garder les traces des sondes de santé : du bruit, en grand nombre.
  filter/sante:
    error_mode: ignore
    traces:
      span:
        - 'attributes["url.path"] == "/sante"'
  # Retirer une donnée personnelle avant qu'elle n'atteigne un outil.
  attributes/masquer:
    actions:
      - key: client.email
        action: delete
  batch:
    timeout: 1s

service:
  pipelines:
    traces:
      receivers: [otlp]
      processors: [filter/sante, attributes/masquer, batch]
      exporters: [file/traces]
    logs:
      receivers: [otlp]
      processors: [attributes/masquer, batch]
      exporters: [file/journaux]
```

- Les **récepteurs** acceptent les signaux : OTLP, mais aussi Prometheus, des fichiers de journaux, des formats plus anciens.
- Les **traitements** s'appliquent dans l'ordre de la liste : filtrer, masquer, enrichir (ajouter l'environnement, la région), échantillonner, regrouper.
- Les **exportateurs** envoient vers les outils. La démonstration écrit dans des fichiers pour pouvoir relire ; en production, ce seraient Tempo ou Jaeger, Prometheus ou Mimir, Loki ou Elasticsearch, ou un service en ligne.

Le pipeline des métriques, lui, n'a que le traitement `batch` : le filtre des sondes ne s'y applique pas, et leurs trois requêtes `200` restent comptées dans `http.server.request.duration` (section 5 de la démonstration). C'est voulu : on ne veut pas de leurs traces, mais on veut savoir si les sondes répondent.

## Ce que le collecteur a fait

Les services ont envoyé l'e-mail du client dans l'attribut `client.email` de chaque étendue et de chaque journal de commande, et ont tracé les trois sondes de santé. Après le collecteur :

```text
=== 6. Ce que le collecteur a fait
sondes /sante : 3 envoyées, 0 traces gardées (filter/sante)
client.email  : envoyé dans 20 étendues et 20 journaux, présent après le collecteur : 0 fois (attributes/masquer)
traces gardées : 20 commandes, dont 4 en échec
```

Masquer au collecteur est un **filet**, pas une excuse : le mieux reste de ne pas mettre de donnée personnelle dans la télémétrie. Mais un attribut ajouté par erreur, ou par une bibliothèque, ne sortira pas de l'entreprise : une règle au collecteur protège tous les services d'un coup ([chapitre I.6](../../../donnees/historisation/) pour ce que le RGPD impose).

## Pourquoi un collecteur

- **Indépendance des outils.** Les services ne parlent qu'OTLP au collecteur. Changer d'outil de traces, en essayer un second en parallèle, passer d'un hébergement à un autre : une modification de la configuration du collecteur, sans redéployer un seul service.
- **Un seul endroit pour les règles.** Masquage, filtrage, enrichissement, quotas : écrits une fois, appliqués à tous les services, quel que soit leur langage.
- **L'échantillonnage.** Garder toutes les traces coûte cher. Le collecteur peut garder 10 % des traces ordinaires, et **toutes** celles en erreur ou trop lentes : c'est l'échantillonnage en queue (*tail sampling*), qui décide une fois la trace complète, ce qu'un service seul ne peut pas faire.
- **La fiabilité.** Le collecteur, au plus près des services (un par machine, ou à côté de chaque service), tamponne et réessaie quand l'outil est indisponible ; les services n'en ressentent rien.

## Ce que coûte la télémétrie

La télémétrie n'est pas gratuite : du temps de calcul dans chaque service, du réseau, et surtout du **stockage**, souvent facturé au volume. Quelques réflexes :

- des **métriques** pour alerter, avec une cardinalité maîtrisée ;
- des **traces échantillonnées**, en gardant les erreurs et les lenteurs ;
- des **journaux** au niveau `INFO` en production, sans données personnelles, et toujours reliés à leur trace.

## La démonstration

Le script [`exemples/observer/demo.sh`](https://github.com/laurentpoirierfr/basic-knowledge/tree/main/exemples/observer) démarre un collecteur OpenTelemetry 0.166.0 (image `otel/opentelemetry-collector-contrib`) avec `collecteur.yaml`, lance les deux services Go, passe vingt commandes et trois sondes, puis relit les fichiers écrits par le collecteur. Les identifiants de trace sont tirés au hasard, mais rien de ce qui est affiché n'en dépend : deux exécutions successives ont donné une sortie identique. Sortie complète : [`resultats.txt`](https://github.com/laurentpoirierfr/basic-knowledge/blob/main/exemples/observer/resultats.txt).

## Ce qu'il faut retenir du chapitre

- **Trois signaux, trois questions** : la trace dit par où et combien de temps, le journal dit quoi et pourquoi, la métrique dit combien et alerte.
- **Le `trace_id` relie tout** : propagé par l'en-tête `traceparent` entre services et dans les messages, porté par chaque journal grâce au contexte.
- **OpenTelemetry est le standard** : une API indépendante des outils, des instrumentations automatiques (`otelhttp`), et l'instrumentation manuelle pour le métier, avec un statut d'erreur explicite.
- **Le collecteur découple les services des outils** : filtrer, masquer, échantillonner, changer de destination, sans toucher au code.
- **La télémétrie a un coût** : cardinalité maîtrisée, échantillonnage, pas de données personnelles.
