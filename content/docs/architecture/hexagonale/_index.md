---
title: "III.3 Architecture hexagonale"
bookCollapseSection: true
weight: 3
---

# Chapitre III.3 — Architecture hexagonale

Le cœur d'une application, ce sont ses règles : le franco de port, la quantité maximale, le prix pris au catalogue et non au client. Tout le reste (HTTP, JSON, SQL, files de messages) n'est que de la tuyauterie pour faire entrer les demandes et sortir les données. L'**architecture hexagonale**, ou **ports et adaptateurs**, sépare les deux : les règles au centre, sans dépendance vers l'extérieur, et la tuyauterie autour, branchée par des interfaces.

## Le fil rouge : passer une commande

Le service de commande de la boutique applique trois règles : une quantité de 1 à 10 par produit, le prix lu dans le catalogue, et la livraison offerte à partir de 50 €, sinon 4,90 €. La démonstration l'écrit en Go, découpé en ports et adaptateurs :

| Ce que montre la démonstration | Résultat |
|---|---|
| Les tests des règles, sans base ni HTTP | 4 tests, en mémoire |
| Un test d'architecture | échoue dès que le domaine importe autre chose que la bibliothèque standard |
| Ce qu'importe chaque paquet | le domaine : rien ; l'adaptateur PostgreSQL : pgx et le domaine |
| Le même scénario HTTP sur deux adaptateurs | mémoire et PostgreSQL : 6 réponses sur 6 identiques |

## Plan du chapitre

1. [Le problème](probleme/) : le handler qui fait tout, et ce qu'il coûte.
2. [Ports et adaptateurs](ports-adaptateurs/) : le domaine, ses ports, les adaptateurs, et le sens des dépendances.
3. [Ce que ça apporte, ce que ça coûte](choisir/) : les tests, les paquets Go, et quand s'en passer.
