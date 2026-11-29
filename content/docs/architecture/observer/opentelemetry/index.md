---
title: "III.7.2 OpenTelemetry"
weight: 2
---

# III.7.2 OpenTelemetry

**OpenTelemetry** (souvent abrégé OTel) est un projet de la Cloud Native Computing Foundation, né en 2019 de la fusion d'OpenTracing et d'OpenCensus. Il définit :

- une **API** et des **SDK** par langage, pour produire traces, métriques et journaux ;
- un **protocole**, OTLP, pour les transmettre ;
- des **conventions sémantiques** : les noms d'attributs communs (`service.name`, `http.request.method`, `url.path`, `http.response.status_code`), pour que tous les services et tous les outils parlent la même langue ;
- un **collecteur**, qui reçoit, traite et réexpédie ([page suivante](../collecteur/)).

Le code applicatif ne dépend que de l'API ; l'outil qui stocke et affiche (Jaeger, Grafana Tempo, Prometheus, Loki, un service en ligne) se choisit et se change ailleurs.

## Instrumenter un service Go

Chaque service crée un fournisseur par signal, tous marqués de son nom, et les relie à un exportateur OTLP :

```go
res := resource.NewSchemaless(attribute.String("service.name", nom))
te, err := otlptracegrpc.New(ctx, otlptracegrpc.WithInsecure(), otlptracegrpc.WithEndpoint(adresse))
// … de même pour les métriques et les journaux
tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(te), sdktrace.WithResource(res))
```

Les fournisseurs envoient par lots, en arrière-plan. À l'arrêt du service, `Shutdown` vide les tampons : sans lui, les dernières secondes de télémétrie sont perdues, et ce sont souvent celles qui expliquent l'arrêt.

### L'instrumentation automatique

Pour HTTP, le paquet `otelhttp` enveloppe un gestionnaire ou un client : il crée une étendue par requête, mesure les durées (`http.server.request.duration`), et pose les attributs des conventions sémantiques.

```go
otelhttp.NewHandler(mux, "", otelhttp.WithTracerProvider(tp), otelhttp.WithMeterProvider(mp),
	otelhttp.WithSpanNameFormatter(func(_ string, r *http.Request) string { return r.Method + " " + r.URL.Path }))
```

Des instrumentations équivalentes existent pour gRPC, les pilotes SQL, les clients de files de messages : elles couvrent l'essentiel sans écrire une ligne de plus.

### L'instrumentation manuelle

Pour ce qui compte dans le métier, on ajoute ses propres étendues et attributs :

```go
ctx, span := s.tracer.Start(r.Context(), "débiter la carte",
	trace.WithAttributes(attribute.String("commande.id", d.Commande)))
defer span.End()
if d.Carte == "refusée" {
	span.SetStatus(codes.Error, "carte refusée")
```

Le **statut d'erreur** est ce qui permet ensuite de retrouver les traces en échec. Un code HTTP `402` n'est pas une erreur pour `otelhttp` côté serveur (c'est une réponse normale à une demande refusée) : c'est au service de dire, par `SetStatus`, que cette commande a échoué.

## Propager le contexte

Pour que le service paiement continue la trace de la boutique, le `trace_id` doit voyager avec la requête. Le client HTTP instrumenté ajoute l'en-tête standard **`traceparent`** (recommandation W3C Trace Context), et le gestionnaire instrumenté du paiement le lit :

```text
=== 2. La propagation du contexte entre les services
en-tête reçu par paiement : traceparent: 00-<trace_id, 32 hex>-<span_id du parent, 16 hex>-01
son trace_id est celui de la trace c01 : oui
```

Une seule ligne le permet, au démarrage : `otel.SetTextMapPropagator(propagation.TraceContext{})`. Le même mécanisme vaut pour les messages : le producteur met `traceparent` dans les en-têtes du message, le consommateur le lit. Sans cela, une saga ([chapitre III.2](../../saga/)) ou un événement de l'outbox ([chapitre II.2](../../../echanges/outbox/)) commence une nouvelle trace à chaque service, et le fil est perdu.

## Relier les journaux aux traces

Le pont `otelslog` fait de `log/slog` un producteur de journaux OpenTelemetry. Chaque appel qui reçoit le contexte de la requête y prend le `trace_id` et le `span_id` :

```go
s.log = otelslog.NewLogger(nom, otelslog.WithLoggerProvider(lp))
// …
s.log.WarnContext(ctx, "carte refusée", "commande.id", d.Commande)
```

Il faut passer `ctx` : `s.log.Warn(…)` sans contexte écrit un journal orphelin, sans trace. Une fois reliés, on part d'une erreur pour retrouver tout ce qui s'est dit pendant la requête :

```text
=== 4. Partir des erreurs : les traces en échec et leurs journaux
c05 : [boutique] paiement refusé · [paiement] carte refusée
c10 : [boutique] paiement refusé · [paiement] carte refusée
c15 : [boutique] paiement refusé · [paiement] carte refusée
c20 : [boutique] paiement refusé · [paiement] carte refusée
```

La [page suivante](../collecteur/) montre où vont ces signaux.
