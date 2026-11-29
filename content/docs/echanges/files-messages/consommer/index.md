---
title: "II.6.2 Consommer sans perdre ni doubler"
weight: 2
---

# II.6.2 Consommer sans perdre ni doubler

## Valider sa position

Un consommateur lit des messages, les traite, et **valide** (*commit*) sa position auprès du courtier : « j'ai traité jusqu'ici ». S'il tombe, le membre qui reprend ses partitions repart de la dernière position validée. Tout dépend du moment de la validation :

| Validation | Si le consommateur tombe | Garantie |
|---|---|---|
| **avant** le traitement | les messages lus mais pas traités sont **perdus** | au plus une fois |
| **après** le traitement | les messages traités mais pas validés sont **relus** | au moins une fois |

Perdre un paiement n'est pas acceptable : on valide **après** le traitement, et l'on accepte de relire. Avec franz-go, on coupe la validation automatique (`kgo.DisableAutoCommit()`) et on valide explicitement :

```go
traiter(r)
verifier(premier.CommitRecords(ctx, r)) // après le traitement, jamais avant
```

## Le consommateur qui tombe

La démonstration publie dix paiements, chacun avec un identifiant d'événement dans ses en-têtes. Le premier consommateur les traite tous, mais ne valide sa position qu'après le sixième, puis tombe :

![Au moins une fois : le premier consommateur traite dix messages et ne valide sa position qu'après le sixième, puis tombe ; le second reprend à la position 6 et relit quatre messages](position.svg)

```text
=== 3. Au moins une fois : un consommateur tombe avant de valider sa position
le premier consommateur traite les messages 1 à 10, valide sa position après le 6e, puis tombe
le second reprend à la position validée : messages reçus au total 14
débits du consommateur naïf          : 14, dont 4 en double
débits avec déduplication par id     : 10
```

Rien n'est perdu, mais quatre paiements sont traités deux fois. Ce n'est pas un défaut de Redpanda : c'est la garantie « au moins une fois », et la seule qu'un système distribué sait offrir sans coût excessif. Valider après chaque message réduit la fenêtre, sans la fermer : le consommateur peut toujours tomber entre le traitement et la validation.

## Dédupliquer

Le consommateur doit donc être **idempotent** ([chapitre II.1](../../idempotence/)) : traiter deux fois le même message ne doit produire l'effet qu'une fois. La démonstration retient les identifiants déjà traités :

```go
id := string(r.Headers[0].Value)
if !dejaTraites[id] {
	dejaTraites[id] = true
	idempotents++ // l'effet : le débit
}
```

En production, la table des identifiants traités vit dans la base du consommateur, et s'écrit **dans la même transaction** que l'effet : c'est le consommateur idempotent du [chapitre II.2](../../outbox/consommateur/). Sinon, on retrouve la double écriture : l'effet sans l'identifiant, ou l'inverse.

L'identifiant doit venir du **producteur** et identifier l'événement, pas le message : si le producteur republie le même événement (l'outbox après une panne), il porte le même identifiant, et le consommateur le reconnaît. La position dans le journal (partition et offset) ne convient pas : un même événement publié deux fois occupe deux positions.

## « Exactement une fois » ?

Kafka propose des transactions et un producteur idempotent, présentés comme « exactement une fois ». Ils garantissent qu'un message produit n'est écrit qu'une fois dans le journal, et qu'un traitement qui lit un topic et écrit dans un autre le fait atomiquement. Dès que l'effet sort du courtier (une base, un e-mail, une API de paiement), la garantie s'arrête : la déduplication côté consommateur reste nécessaire.

La [page suivante](../echecs/) traite le cas inverse : un message que le consommateur n'arrive pas à traiter.
