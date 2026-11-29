---
title: "III.2.2 La saga"
weight: 2
---

# III.2.2 La saga

Une **saga** est une suite de transactions locales T1, T2, … Tn, chacune validée dans la base de son service. À chaque transaction Ti qui peut devoir être défaite correspond une **compensation** Ci. Si l'étape Tk échoue, on exécute Ck-1, …, C1, dans l'ordre inverse. Le mot vient d'un article de 1987 sur les transactions longues : il ne date pas des microservices.

## Les étapes et leurs compensations

![Une saga de cinq transactions locales ; l'étape 4 est refusée, et les compensations C3, C2, C1 s'exécutent dans l'ordre inverse](saga.svg)

```go
var etapes = []etape{
	{"créer la commande", "annuler la commande", creerCommande, annulerCommande},
	{"réserver le stock", "libérer le stock", reserverStock, libererStock},
	{"débiter la carte", "rembourser", debiter, rembourser},
	{"réserver la livraison", "annuler la livraison", reserverLivraison, annulerLivraison},
	{"confirmer la commande", "", confirmerCommande, nil},
}
```

Quand l'adresse d'Ana est hors zone, la saga s'arrête à l'étape 4 et défait les trois premières :

```text
=== 5. Adresse hors zone : toute la chaîne de compensation
1. créer la commande : fait
2. réserver le stock : fait
3. débiter la carte : fait
4. réserver la livraison : REFUS, adresse hors zone de livraison
   compenser 3 : rembourser, fait
   compenser 2 : libérer le stock, fait
   compenser 1 : annuler la commande, fait
saga c4 : ANNULEE
bilan : commande c4 ANNULEE · casque disponible 9 · paiement : DEBIT 49,90 €, REMBOURSEMENT 49,90 €
```

## Compenser n'est pas annuler

Une transaction annulée (`ROLLBACK`) n'a jamais existé. Une étape compensée **a existé**, et d'autres ont pu la voir :

- le débit reste sur le relevé d'Ana, suivi d'un remboursement : deux opérations, pas zéro ;
- la commande existe toujours, au statut `ANNULEE`, et peut figurer dans l'historique ([chapitre I.6](../../../donnees/historisation/)) ;
- un e-mail « commande confirmée » déjà parti ne se rattrape pas : la compensation est un second e-mail, « commande annulée ».

Une compensation est donc une **action métier**, que l'on conçoit avec le métier : un remboursement, un avoir, des excuses. Certaines étapes n'ont pas de compensation raisonnable (l'e-mail, le colis remis au transporteur) : on les place **en dernier**, après l'étape au-delà de laquelle la saga ne peut plus échouer.

## Ordonner les étapes

L'ordre des étapes n'est pas neutre :

- **D'abord ce qui échoue souvent et se compense facilement** : créer la commande, réserver le stock.
- **Ensuite ce qui coûte à compenser** : le débit, dont le remboursement se voit et prend des jours.
- **En dernier ce qui ne se compense pas** : confirmer, envoyer l'e-mail, expédier.

Ici, l'étape 4, réserver la livraison, est la dernière qui puisse échouer. Placée avant le débit, elle aurait évité le remboursement du scénario « hors zone ». C'est un choix à faire avec le métier : vérifier l'adresse avant de débiter est souvent meilleur.

## Orchestration ou chorégraphie

Deux façons d'enchaîner les étapes :

![Orchestration : un orchestrateur appelle chaque service tour à tour ; chorégraphie : chaque service publie un événement auquel le suivant réagit](orchestration-choregraphie.svg)

- **Orchestration** : un composant, l'orchestrateur, connaît la liste des étapes, envoie à chaque service sa **commande** ([chapitre II.3](../../../echanges/sync-async/commande-evenement/)), et enregistre où en est la saga. L'enchaînement se lit en un seul endroit, se teste, se surveille.
- **Chorégraphie** : il n'y a pas de chef. Chaque service réagit à un **événement** et en publie un autre : le stock réagit à `CommandeCreee` et publie `StockReserve`, auquel réagit le paiement, et ainsi de suite. Les compensations suivent le même chemin : le stock réagit aussi à `PaiementRefuse`.

La chorégraphie est séduisante pour deux ou trois étapes : peu de code, des services indépendants. Au-delà, l'enchaînement n'est écrit nulle part, les cycles d'événements deviennent possibles, et savoir où en est la commande d'Ana demande de recouper quatre journaux. La démonstration utilise une orchestration, et c'est le choix par défaut à recommander.

La [page suivante](../solide/) montre ce qu'il faut pour qu'une saga résiste aux pannes.
