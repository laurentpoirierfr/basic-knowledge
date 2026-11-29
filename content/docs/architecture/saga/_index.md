---
title: "III.2 Saga plutôt que transaction distribuée"
bookCollapseSection: true
weight: 2
---

# Chapitre III.2 — Saga plutôt que transaction distribuée

Dans une seule base, une commande se passe en une transaction : on crée la commande, on décrémente le stock, on enregistre le paiement, et tout réussit ou rien ([chapitre I.3](../../donnees/transactions/)). Dès que ces données vivent dans plusieurs services, chacun avec sa base, il n'y a plus de transaction commune. Il reste deux voies : coordonner une **transaction distribuée**, ou enchaîner des transactions locales et **compenser** celles qui ont réussi quand une suivante échoue. Cette seconde voie s'appelle une **saga**.

## Le fil rouge : une commande à travers quatre services

La boutique est découpée en services : commande, stock, paiement, livraison. Passer une commande d'Ana, c'est maintenant cinq étapes dans quatre bases : créer la commande, réserver le stock, débiter la carte, réserver la livraison, confirmer la commande.

La démonstration donne un schéma PostgreSQL à chaque service, qui n'écrit que dans le sien par ses propres transactions. Un orchestrateur écrit en Go enchaîne les étapes :

| Scénario | Résultat |
|---|---|
| Validation à deux phases, coordinateur tombé | le stock reste verrouillé, une autre commande échoue après 1 s d'attente |
| Saga réussie | commande confirmée, stock 9, un débit |
| Carte refusée | stock libéré, commande annulée |
| Adresse hors zone | remboursement, stock libéré, commande annulée |
| Orchestrateur tombé après le débit | reprise depuis l'état enregistré, **un seul** débit |
| Compensation en échec deux fois | troisième essai réussi, stock rendu |
| Pendant une saga qui sera annulée | Bob voit une rupture qui n'en est pas une |

## Plan du chapitre

1. [Pourquoi pas une transaction distribuée](transaction-distribuee/) : la validation à deux phases, et ce qu'elle bloque quand le coordinateur disparaît.
2. [La saga](saga/) : des transactions locales et leurs compensations ; orchestration ou chorégraphie.
3. [Une saga solide](solide/) : un état enregistré pour reprendre, des étapes idempotentes, des compensations qui ne renoncent jamais, et l'isolation qui manque.
