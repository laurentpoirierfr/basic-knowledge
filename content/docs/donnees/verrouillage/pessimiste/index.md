---
title: "I.4.3 Le verrouillage pessimiste, et que choisir"
weight: 3
aliases:
  - /docs/verrouillage/pessimiste/
---

# I.4.3 Le verrouillage pessimiste, et que choisir

Le verrouillage pessimiste parie que les conflits sont probables, ou coûteux. Il réserve la donnée avant de la modifier : les autres attendent, ou sont refusés.

## Dans une transaction : `SELECT … FOR UPDATE`

Pour un traitement court qui lit, décide puis écrit, le verrou de ligne de PostgreSQL suffit. C'est le remède 1b du [chapitre I.3](../../transactions/isolation/) :

```sql
BEGIN;
SELECT stock FROM produit WHERE id = $1 FOR UPDATE;  -- les autres attendent ici
-- décision dans l'application
UPDATE produit SET stock = $2 WHERE id = $1;
COMMIT;                                              -- le verrou est libéré
```

PostgreSQL propose deux variantes pour ne pas attendre indéfiniment :

- **`FOR UPDATE NOWAIT`** échoue aussitôt si la ligne est déjà verrouillée ;
- **`SET lock_timeout = '2s'`** borne l'attente pour toute la session ou la transaction.

Ce verrou ne vit que le temps de la transaction. Il ne convient pas à une édition humaine de plusieurs minutes ([page I.4.1](../probleme/)).

## Entre deux requêtes : le verrou d'édition

Pour réserver une fiche pendant qu'un humain la modifie, on écrit le verrou **dans la donnée** : qui le détient, et jusqu'à quand.

```sql
ALTER TABLE produit
  ADD COLUMN verrou_par    text,
  ADD COLUMN verrou_expire timestamptz;

-- Prendre le verrou : libre, expiré, ou déjà à moi
UPDATE produit
SET verrou_par = $2, verrou_expire = now() + interval '5 minutes'
WHERE id = $1
  AND (verrou_par IS NULL OR verrou_expire < now() OR verrou_par = $2)
RETURNING verrou_par;
-- 0 ligne : quelqu'un d'autre édite, on répond 423 Locked
```

Trois règles rendent ce verrou fiable.

- **Il expire.** Un administrateur qui ferme son onglet ou part déjeuner ne bloque pas la fiche pour toujours. Le client renouvelle le verrou tant que le formulaire est ouvert, par exemple toutes les minutes. C'est un **bail** (*lease*) plutôt qu'un verrou.
- **L'écriture le vérifie.** Un verrou que l'enregistrement ne contrôle pas n'est qu'une convention : un client qui ne le demande pas écrase quand même la fiche. Le `PUT` de la démonstration ajoute la condition du verrou à celle de la version.
- **On le garde avec la version.** Un bail peut expirer pendant qu'Alice saisit encore. Si Bob prend la main entre-temps et enregistre, la version a changé : le contrôle optimiste détecte le conflit quand Alice enregistre enfin. Les deux mécanismes se complètent.

La démonstration :

```text
3. Verrouillage pessimiste : verrou d'édition de 5 minutes
  alice  demande le verrou d'édition                    → 204 No Content
  bob    demande le verrou d'édition                    → 423 Locked : fiche en cours d'édition par alice
  bob    enregistre quand même, avec If-Match "v1"      → 423 Locked : fiche en cours d'édition par alice
  alice  baisse le prix et enregistre                   → 204 No Content
  alice  libère le verrou                               → 204 No Content
  bob    demande le verrou d'édition                    → 204 No Content
```

Bob est prévenu **avant** de commencer sa saisie, et pas après. C'est tout l'intérêt du pessimisme pour un humain : il ne perd pas son travail.

## Pour les traitements : les verrous consultatifs

Quand le verrou ne porte pas sur une ligne mais sur une tâche (« un seul calcul de facturation à la fois »), PostgreSQL offre des **verrous consultatifs** : des verrous nommés par un entier, sans table.

```sql
SELECT pg_try_advisory_lock(hashtext('facturation-mensuelle'));
-- true : on a le verrou ; false : un autre processus fait déjà le travail
```

La variante `pg_try_advisory_xact_lock` libère le verrou à la fin de la transaction, ce qui évite d'oublier de le relâcher. C'est aussi l'outil utilisé pour répartir les relais de l'outbox par commande au [chapitre II.2](../../../echanges/outbox/table-relais/).

## Que choisir

| Situation | Mécanisme |
|---|---|
| Lire, décider et écrire dans un même traitement court | `SELECT … FOR UPDATE`, avec `NOWAIT` ou `lock_timeout` |
| Édition humaine, conflits rares | Optimiste : colonne `version`, `ETag` et `If-Match` obligatoire |
| Édition humaine longue, conflits fréquents ou saisie coûteuse | Pessimiste : verrou d'édition avec expiration, **et** contrôle de version |
| API publique, clients que l'on ne maîtrise pas | Optimiste : pas d'état à gérer côté serveur, et les clients HTTP le comprennent |
| Une tâche qui ne doit tourner qu'une fois à la fois | Verrou consultatif |
| Compteurs, stocks, soldes | Ni l'un ni l'autre : le décrément atomique du [chapitre I.3](../../transactions/isolation/) |

## Ce qu'il faut retenir du chapitre

- **Une modification humaine dure plus longtemps qu'une transaction.** Les verrous de base de données ne peuvent pas la couvrir.
- **L'optimiste détecte, le pessimiste prévient.** Le premier dit à Alice que sa saisie est en conflit ; le second dit à Bob de ne pas commencer.
- **Une colonne `version` et `If-Match` obligatoire** suffisent dans la plupart des cas. Le `412` se montre à l'utilisateur, il ne se masque pas.
- **Un verrou d'édition expire et se vérifie à l'écriture.** Sinon, il bloque pour toujours ou ne protège de rien.
- **Les deux se combinent** : un bail pour prévenir, une version pour garantir.
