---
title: "III. Architecture"
bookCollapseSection: true
weight: 3
---

# Partie III — Architecture

Comment répartir un système en plusieurs morceaux, bases, copies et services, sans perdre de vue ce que chacun garantit et ce qu'il coûte.

- **III.1** [Cohérence forte ou cohérence à terme](coherence/) : ce que l'on accepte de lire en retard, et comment le rendre supportable.
- **III.2** [Saga plutôt que transaction distribuée](saga/) : enchaîner des transactions locales et compenser au lieu d'annuler.
- **III.3** [Architecture hexagonale](hexagonale/) : les règles au centre, la tuyauterie autour, branchée par des ports.
- **III.4** [Découper un système](decouper/) : monolithe, modules ou services ; couper selon le métier, et tenir les frontières.
- **III.5** [Mettre en cache](cache/) : où cacher, comment remplir, et invalider sans se tromper.
- **III.6** [Authentification et autorisation](authentification/) : OAuth 2 et OpenID Connect, les pièges des JWT, et vérifier le propriétaire de chaque objet.
- **III.7** [Observer un système](observer/) : traces, journaux et métriques avec OpenTelemetry, reliés par le contexte de trace, et le collecteur.
- **III.8** [Résilience](resilience/) : délais d'attente, nouvelles tentatives sans tempête, coupe-circuit, limitation de débit.
- **III.9** [Tester un système](tests/) : la pyramide des tests, une vraie base en conteneur jetable, les tests de contrat entre services.
