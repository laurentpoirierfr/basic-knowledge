---
title: "I.2.1 Technique ou fonctionnelle"
weight: 1
aliases:
  - /docs/choix-cle/technique-fonctionnelle/
---

# I.2.1 Clé technique ou clé fonctionnelle

## Deux familles

Une **clé fonctionnelle**, ou *clé naturelle*, vient du métier : un e-mail, un code EAN, un numéro SIRET, un code pays. Elle existe en dehors du système, et les utilisateurs la connaissent.

Une **clé technique**, ou *clé de substitution* (*surrogate key*), est fabriquée par le système et ne signifie rien : un compteur, un UUID. Personne ne la saisit, personne ne la retient.

## Ce qu'on attend d'une clé primaire

| Qualité | Pourquoi |
|---|---|
| **Unique** | C'est la définition même d'une clé. |
| **Toujours présente** | Une ligne sans clé ne peut être ni retrouvée ni référencée. |
| **Stable** | La clé est recopiée partout où l'objet est référencé. Si elle change, il faut tout modifier. |
| **Compacte** | Elle est stockée dans chaque index et dans chaque clé étrangère. |
| **Sans logique cachée** | Si une partie de la clé a un sens (une année, un code agence), ce sens finira par changer. |

Une clé technique remplit ces cinq conditions par construction. Une clé fonctionnelle remplit presque toujours la première, et rarement toutes les autres.

## Pourquoi les clés fonctionnelles déçoivent

Les candidats de la boutique échouent chacun sur un critère différent.

- **L'e-mail n'est pas stable.** Un client change d'adresse, ou corrige une faute de frappe. Si l'e-mail est la clé primaire, chaque commande qui le référence doit être modifiée.
- **L'EAN n'est pas toujours présent.** Un produit artisanal n'en a pas, et un produit vendu dans un nouveau conditionnement en reçoit un nouveau, alors que c'est le même article au catalogue.
- **Le numéro de commande porte une logique.** `CMD-2026-000042` contient une année et un format. Le jour où le format change (un préfixe par pays, par exemple), la clé change aussi.
- **Le nom de catégorie sera renommé.** « Promo » deviendra « Bons plans ».

Les identifiants réglementaires ajoutent leurs propres pièges. Un numéro SIRET identifie un établissement : il change quand l'entreprise déménage. Le numéro de sécurité sociale (NIR) est une donnée dont l'usage est strictement encadré en France : il n'a rien à faire dans les clés, les URL et les journaux d'une boutique.

![Changement d'e-mail : avec l'e-mail en clé primaire, la ligne client et chaque commande sont modifiées ; avec une clé technique, seule la ligne client change](propagation.svg)

## Le compromis courant

On prend une clé technique comme clé primaire, et on protège la clé fonctionnelle par une contrainte `UNIQUE`.

```sql
CREATE TABLE client (
  id     uuid PRIMARY KEY DEFAULT uuidv7(),
  email  text NOT NULL,
  nom    text NOT NULL
);

-- Unicité de l'e-mail, sans tenir compte de la casse
CREATE UNIQUE INDEX client_email_uq ON client (lower(email));

CREATE TABLE commande (
  id         uuid PRIMARY KEY DEFAULT uuidv7(),
  numero     text NOT NULL UNIQUE,         -- CMD-2026-000042, montré au client
  client_id  uuid NOT NULL REFERENCES client(id),
  passee_le  timestamptz NOT NULL DEFAULT now()
);
```

Chaque clé joue alors son rôle.

- **La clé technique** sert aux relations : clés étrangères, jointures, messages entre services. Elle ne change jamais.
- **La clé fonctionnelle** sert aux humains et aux autres systèmes : recherche, import, affichage. Elle peut changer, et ce changement ne touche qu'une ligne.

> [!WARNING]
> Une clé technique seule n'empêche pas les doublons. Sans la contrainte `UNIQUE`, le même client peut être créé deux fois avec deux identifiants différents. Le compromis ne fonctionne que si la clé fonctionnelle reste protégée.

La contrainte `UNIQUE` rend aussi les imports idempotents. Rejouer deux fois le même fichier de clients ne crée pas de doublon :

```sql
INSERT INTO client (email, nom)
VALUES ('ana@exemple.fr', 'Ana')
ON CONFLICT (lower(email)) DO UPDATE SET nom = excluded.nom;
```

## Quand la clé fonctionnelle est le bon choix

La règle a des exceptions, toutes dans des cas où la clé métier est réellement stable.

- **Les tables de référence normalisées.** Le code pays `FR` (ISO 3166) et le code devise `EUR` (ISO 4217) sont courts, stables et lisibles. Une clé technique n'y apporterait qu'une jointure de plus.
- **Les tables de jointure.** `produit_categorie` a pour clé `(produit_id, categorie_id)`. Ajouter un identifiant propre ne sert à rien.
- **Les parties composées.** La ligne de commande a pour clé `(commande_id, numero)`, comme au [chapitre I.1](../../composition-agregation/stockage/). Son identité dépend de sa commande, et personne ne la référence de l'extérieur.

Dans les deux derniers cas, la clé est faite de clés techniques : elle en hérite la stabilité.

Reste à choisir la forme de la clé technique. C'est l'objet de la [page suivante](../formats/).
