---
title: "III.9.3 Les tests de contrat"
weight: 3
---

# III.9.3 Les tests de contrat

## Le problème entre deux équipes

La boutique appelle l'API de paiement, écrite par une autre équipe. Chacune teste son code. Un jour, l'équipe du paiement renomme le champ `statut` de sa réponse en `etat`, met à jour ses propres tests, et livre. Ses tests passent. Ceux de la boutique aussi : ils utilisent un faux paiement, qui répond toujours `statut`. En production, la boutique lit un statut vide, et ne sait plus si les paiements sont acceptés.

Le test de bout en bout aurait vu le problème, à condition de démarrer les deux services ensemble, dans la bonne version, avec leurs bases : lent et fragile ([page III.9.1](../pyramide/)). Le **test de contrat** le voit en millisecondes, sans démarrer l'autre.

## Le contrat, écrit par le consommateur

![Le contrat écrit par la boutique, consommateur, est rejoué contre l'API du paiement, fournisseur ; chacun a son test, sans démarrer l'autre service](contrat.svg)

Le **consommateur** (la boutique) écrit ce qu'il envoie et ce qu'il **lit** dans la réponse, et rien de plus :

```json
{
  "description": "un paiement accepté",
  "requete": {
    "methode": "POST",
    "chemin": "/paiements",
    "corps": {"commande": "c1", "montantCentimes": 4990, "carte": "valide"}
  },
  "reponse": {
    "statut": 201,
    "corps": {"id": "<texte>", "statut": "ACCEPTE", "montantCentimes": 4990}
  }
}
```

Deux tests s'appuient sur ce fichier :

- **Côté consommateur**, le client de la boutique est testé contre un faux paiement qui répond **exactement** le contrat : la boutique sait lire ce qu'elle a demandé.
- **Côté fournisseur**, les requêtes du contrat sont envoyées à la **vraie** API du paiement, et ses réponses comparées au contrat. Les champs en plus sont tolérés (le lecteur tolérant du [chapitre II.4](../../../echanges/evolution-api/)) ; les champs absents, renommés ou changés font échouer le test.

```text
=== 3. Le contrat boutique → paiement
--- PASS: TestClientSelonLeContrat
    --- PASS: TestClientSelonLeContrat/un_paiement_accepté
    --- PASS: TestClientSelonLeContrat/une_carte_refusée
ok  	boutique
--- PASS: TestPaiementAccepte
--- PASS: TestContratBoutique
    --- PASS: TestContratBoutique/un_paiement_accepté
    --- PASS: TestContratBoutique/une_carte_refusée
ok  	paiement
```

## Le champ renommé

L'équipe du paiement renomme `statut` en `etat`, et met à jour son propre test :

```text
=== 4. Le paiement renomme « statut » en « etat »
--- PASS: TestClientSelonLeContrat
    --- PASS: TestClientSelonLeContrat/un_paiement_accepté
    --- PASS: TestClientSelonLeContrat/une_carte_refusée
ok  	boutique
--- PASS: TestPaiementAccepte
    paiement_test.go:38: contrat de boutique non respecté : champ "statut" absent
    paiement_test.go:38: contrat de boutique non respecté : champ "statut" absent
--- FAIL: TestContratBoutique
    --- FAIL: TestContratBoutique/un_paiement_accepté
    --- FAIL: TestContratBoutique/une_carte_refusée
FAIL
FAIL	paiement
```

Le test de l'équipe du paiement passe : il suit ses propres choix. Le test de contrat échoue, **dans l'intégration continue du paiement**, avant la livraison, en nommant le consommateur qui serait cassé. L'équipe sait à qui parler, et peut faire évoluer son API sans casser ([chapitre II.4](../../../echanges/evolution-api/compatibilite/)) : ajouter `etat`, garder `statut` le temps que la boutique migre.

## En pratique

La démonstration implémente le principe en une soixantaine de lignes : un fichier JSON, et une fonction qui compare. Des outils dédiés, comme **Pact**, ajoutent ce qui manque à grande échelle : des règles de correspondance plus riches (un type, une expression régulière, une liste d'au moins un élément), un **courtier** qui stocke les contrats de chaque consommateur et dit, avant un déploiement, si la version du fournisseur respecte tous ceux qui sont en production. Le même principe vaut pour les messages : le contrat décrit l'événement que le consommateur lit ([chapitre II.3](../../../echanges/sync-async/commande-evenement/)).

## La démonstration

Le script [`exemples/tests/demo.sh`](https://github.com/laurentpoirierfr/basic-knowledge/tree/main/exemples/tests) lance les quatre séries de tests avec `go test`, dont deux échouent volontairement (le faux naïf, le champ renommé), puis résume ce que coûte chaque étage. Il utilise testcontainers, avec docker ou le socket de podman. Deux exécutions successives ne diffèrent que par la durée du test PostgreSQL (3 ou 4 s). Sortie complète : [`resultats.txt`](https://github.com/laurentpoirierfr/basic-knowledge/blob/main/exemples/tests/resultats.txt).

## Ce qu'il faut retenir du chapitre

- **Tester chaque règle à l'étage le plus bas possible** : beaucoup de tests unitaires rapides, quelques tests de bout en bout pour les parcours vitaux.
- **Des tests pilotés par table**, centrés sur les cas limites.
- **Un faux doit passer la même suite que le vrai** : sinon il ment, et les tests qui l'utilisent rassurent à tort.
- **Une vraie base en conteneur jetable** (testcontainers) pour les tests d'intégration : quelques secondes, et la vérité sur les contraintes et la traduction des erreurs.
- **Les tests de contrat** relient deux équipes sans démarrer leurs services ensemble : le consommateur écrit ce qu'il lit, le fournisseur le rejoue avant chaque livraison.
