---
title: "III.7.1 Les trois signaux"
weight: 1
---

# III.7.1 Les trois signaux

On parle des « trois piliers » de l'observabilité. Chacun répond à une question différente, et aucun ne suffit seul.

![Les trois signaux d'une commande : la cascade des cinq étendues de la trace c01 dans les services boutique et paiement, ses deux journaux reliés par le trace_id, et la métrique agrégée des commandes](signaux.svg)

## La trace : par où est passée cette requête ?

Une **trace** suit une requête à travers tous les services qu'elle traverse. Elle est faite d'**étendues** (*spans*) : une par étape (une requête HTTP reçue, un appel sortant, une requête SQL, un calcul), avec un début, une fin, des attributs et un statut. Toutes les étendues d'une requête partagent un **`trace_id`**, et chacune connaît son parent : on obtient une arborescence, que les outils affichent en cascade.

```text
=== 1. Une commande, une trace : c01
POST /commandes                [boutique, serveur]
  lire le panier               [boutique, interne]
  appel POST /paiements        [boutique, client]
    POST /paiements            [paiement, serveur]
      débiter la carte         [paiement, interne]
5 étendues, 2 services, un seul trace_id
```

La trace répond aux questions de **latence** et de **dépendance** : où passe le temps de cette commande lente, quel service a échoué, qui appelle qui. Elle coûte cher en volume : une étendue par étape et par requête. On en garde souvent un échantillon ([page III.7.3](../collecteur/)).

## Le journal : que s'est-il passé ?

Un **journal** (*log*) est un événement daté, avec un niveau de gravité, un message et des attributs. C'est le signal le plus ancien et le plus détaillé : le motif d'un refus, la valeur reçue, l'exception levée. Deux règles le rendent exploitable :

- **Structuré** : des attributs (`commande.id=c01`), pas une phrase à analyser par expression régulière. En Go, `log/slog` le fait nativement.
- **Relié à la trace** : chaque enregistrement porte le `trace_id` et le `span_id` de la requête en cours. On passe alors d'une trace à ses journaux, et d'un journal à sa trace.

```text
=== 3. Les journaux de la commande c01, retrouvés par son trace_id
[boutique] INFO commande reçue  commande.id=c01
[paiement] INFO carte débitée   commande.id=c01
```

## La métrique : combien, et est-ce que ça empire ?

Une **métrique** est une mesure agrégée dans le temps : un **compteur** (commandes passées), une **jauge** (connexions ouvertes), un **histogramme** (répartition des durées). Elle ne dit rien d'une requête en particulier, mais elle est peu coûteuse, se garde longtemps, et c'est elle qui déclenche les **alertes** : « plus de 5 % de paiements refusés depuis dix minutes ».

```text
=== 5. Les métriques
boutique.commandes : payee 16, refusee 4
http.server.request.duration, boutique : requêtes par code, 200 : 3, 201 : 16, 402 : 4
http.server.request.duration, paiement : requêtes par code, 201 : 16, 402 : 4
```

Une métrique doit garder un petit nombre de combinaisons d'attributs (sa **cardinalité**) : un compteur par `resultat`, oui ; un compteur par `commande.id`, non, ce serait une série par commande. L'identifiant de commande va dans la trace et le journal, pas dans la métrique.

## Les trois ensemble

| | Trace | Journal | Métrique |
|---|---|---|---|
| Répond à | par où, combien de temps | quoi, pourquoi | combien, quelle tendance |
| Granularité | une requête | un événement | un agrégat |
| Volume | élevé : on échantillonne | élevé : on filtre par niveau | faible : on garde longtemps |
| Usage typique | enquêter sur une requête lente | comprendre une erreur | alerter, suivre une tendance |

Le parcours classique d'un incident les enchaîne : la **métrique** alerte (les refus montent), la **trace** montre où (le service paiement), le **journal** dit pourquoi (la banque refuse). Encore faut-il que les trois parlent la même langue et portent le même `trace_id` : c'est ce qu'apporte OpenTelemetry ([page suivante](../opentelemetry/)).
