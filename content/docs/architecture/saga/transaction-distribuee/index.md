---
title: "III.2.1 Pourquoi pas une transaction distribuée"
weight: 1
---

# III.2.1 Pourquoi pas une transaction distribuée

## Le problème

Quand la commande, le stock et le paiement vivent dans trois bases, chacune peut valider ou annuler ses propres transactions, mais aucune ne sait ce que font les autres. Si le stock est décrémenté et que le paiement échoue, rien n'annule le stock tout seul. C'est la double écriture du [chapitre II.2](../../../echanges/outbox/double-ecriture/), en plus grand.

## La validation à deux phases

La réponse classique est la **validation à deux phases** (*two-phase commit*, 2PC). Un **coordinateur** pilote les bases participantes :

1. **Préparer.** Le coordinateur demande à chaque participant de faire son travail et de se tenir prêt. Le participant écrit tout sur disque, garde ses verrous, et vote **oui** (je validerai quoi qu'il arrive) ou **non**.
2. **Valider.** Si tous ont voté oui, le coordinateur leur dit de valider ; sinon, d'annuler.

PostgreSQL sait être participant : `PREPARE TRANSACTION 'id'` met une transaction en attente, `COMMIT PREPARED 'id'` ou `ROLLBACK PREPARED 'id'` la termine, depuis n'importe quelle connexion. La fonctionnalité est désactivée par défaut (`max_prepared_transactions = 0`), et la documentation précise qu'elle n'est pas destinée aux applications, mais à un gestionnaire de transactions externe qui joue le coordinateur.

## Ce que bloque un coordinateur absent

![Validation à deux phases : le coordinateur demande aux participants de se préparer, ils votent oui, puis il tombe ; les participants restent bloqués avec leurs verrous](deux-phases.svg)

Un participant qui a voté oui a **promis** de valider. Il ne peut plus annuler seul, ni valider seul : il ne sait pas ce qu'ont voté les autres. Si le coordinateur tombe entre les deux phases, le participant attend, avec ses verrous. La démonstration le montre sur le stock :

```text
=== 1. Transaction distribuée : le coordinateur disparaît entre les deux phases
phase 1 : le stock vote oui (PREPARE TRANSACTION 'commande-c0') et garde son verrou
le coordinateur tombe avant la phase 2 : ni COMMIT ni ROLLBACK
pg_prepared_xacts : commande-c0 toujours préparée, sa connexion est fermée
une autre commande de clavier attend 1 s le verrou, puis échoue : 55P03 canceling statement due to lock timeout
un administrateur tranche à la main : COMMIT PREPARED 'commande-c0'
la commande suivante passe : clavier disponible 3
```

La connexion du coordinateur est fermée, et pourtant la transaction préparée survit : c'est voulu, puisqu'elle a promis de valider. Elle survit même à un redémarrage de PostgreSQL. Jusqu'à ce que quelqu'un tranche, plus personne ne peut commander de clavier.

## Pourquoi on l'évite entre services

La validation à deux phases est correcte, et utilisée à l'intérieur de certaines bases distribuées. Entre services, elle pose trois problèmes :

- **Elle bloque.** Une panne du coordinateur ou d'un participant immobilise des lignes chez tous les autres. La disponibilité du système devient celle du maillon le plus faible.
- **Elle allonge les verrous.** Chaque ligne reste verrouillée le temps de l'aller-retour le plus lent, au lieu de quelques millisecondes.
- **Elle suppose que tout le monde la parle.** Un prestataire de paiement, une file de messages, une API de transporteur ne proposent pas de « préparer » : on ne peut pas mettre un débit bancaire en attente de la décision d'un coordinateur.

On renonce donc à l'atomicité globale. Chaque service valide ses transactions locales tout de suite, et l'on prévoit comment **défaire par une action inverse** ce qui a été validé, si la suite échoue. C'est la [saga](../saga/).
