---
title: "II. Échanges entre systèmes"
bookCollapseSection: true
weight: 2
---

# Partie II — Échanges entre systèmes

Comment des services qui communiquent par le réseau restent d'accord, alors que chaque appel peut échouer, se perdre ou être rejoué.

- **II.1** [Idempotence et rejeux](idempotence/) : rejouer un paiement sans débiter deux fois.
- **II.2** [Le pattern outbox](outbox/) : prévenir les autres services sans perdre d'événement.
- **II.3** [Synchrone ou asynchrone](sync-async/) : appeler et attendre, ou publier et continuer.
- **II.4** [Faire évoluer une API](evolution-api/) : changer le serveur sans que ses clients s'en aperçoivent.
- **II.5** [Les erreurs d'API](erreurs-api/) : dire non clairement, sans rien révéler de l'intérieur.
- **II.6** [Files de messages en pratique](files-messages/) : partitions et ordre par clé, groupes de consommateurs, au moins une fois, messages morts ; avec Redpanda.
- **II.7** [Pagination et recherche](pagination/) : décalage ou curseur, tri stable, jeton opaque, et l'index qui sert filtre et tri.
