---
title: "I.4.2 Le verrouillage optimiste"
weight: 2
aliases:
  - /docs/verrouillage/optimiste/
---

# I.4.2 Le verrouillage optimiste

Le verrouillage optimiste parie que les conflits sont rares. Il ne réserve rien, laisse chacun lire et modifier, et vérifie au moment d'écrire que personne n'a modifié la donnée entre-temps. Malgré son nom, il ne pose aucun verrou.

## Une colonne `version`

Chaque ligne porte un numéro de version, incrémenté à chaque modification :

```sql
ALTER TABLE produit ADD COLUMN version bigint NOT NULL DEFAULT 1;
```

Le client lit la fiche et sa version. Pour enregistrer, il renvoie la version lue, et la mise à jour ne s'applique que si elle n'a pas changé :

```sql
UPDATE produit
SET libelle = $3, description = $4, prix = $5, version = version + 1
WHERE id = $1 AND version = $2      -- la version lue par le client
RETURNING version;
```

- **Une ligne modifiée** : personne n'est passé entre-temps. La nouvelle version est renvoyée au client.
- **Aucune ligne modifiée** : la fiche a changé depuis la lecture. C'est un conflit, et c'est au client de décider quoi faire.

La condition `version = $2` est vérifiée par la base au moment de l'écriture, sous le verrou de ligne que pose tout `UPDATE`. Deux enregistrements simultanés avec la même version ne peuvent donc pas réussir tous les deux.

## En HTTP : `ETag` et `If-Match`

HTTP a prévu ce mécanisme (RFC 9110). Le serveur renvoie la version de la ressource dans l'en-tête `ETag`, et le client la rend dans `If-Match` quand il modifie :

| Échange | En-tête | Réponse en cas de problème |
|---|---|---|
| `GET /produits/1` | réponse : `ETag: "v1"` | |
| `PUT /produits/1` | requête : `If-Match: "v1"` | `412 Precondition Failed` si la ressource n'est plus en `v1` |
| `PUT /produits/1` sans `If-Match` | | `428 Precondition Required` si le serveur l'exige |

![Diagramme de séquence : Alice et Bob lisent la version v1 ; Bob enregistre avec If-Match v1 et obtient v2 ; Alice enregistre avec If-Match v1 et reçoit 412 ; elle recharge en v2 et enregistre avec succès](etag.svg)

Le gestionnaire Go de la démonstration, simplifié (la version complète vérifie aussi le verrou d'édition de la [page I.4.3](../pessimiste/)) :

```go
func (a *API) ecrireAvecIfMatch(w http.ResponseWriter, r *http.Request) {
	attendue, ok := versionDe(r.Header.Get("If-Match"))
	if !ok {
		http.Error(w, "en-tête If-Match obligatoire", http.StatusPreconditionRequired) // 428
		return
	}
	var p Produit
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var nouvelle int64
	err := a.pool.QueryRow(r.Context(),
		`UPDATE produit SET libelle = $3, description = $4, prix = $5, version = version + 1
		 WHERE id = $1 AND version = $2
		 RETURNING version`,
		r.PathValue("id"), attendue, p.Libelle, p.Description, p.Prix).Scan(&nouvelle)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "la fiche a été modifiée depuis votre lecture", http.StatusPreconditionFailed) // 412
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("ETag", etag(nouvelle))
	w.WriteHeader(http.StatusNoContent)
}
```

Rendre `If-Match` obligatoire (`428`) est important : sans cela, un client qui oublie l'en-tête retombe dans le scénario sans contrôle, sans que personne ne s'en aperçoive.

La démonstration rejoue le scénario de la page précédente :

```text
2. Verrouillage optimiste : ETag et If-Match
  alice  ouvre la fiche, ETag "v1"                      → 200 OK
  bob    ouvre la fiche, ETag "v1"                      → 200 OK
  bob    enregistre avec If-Match "v1"                  → 204 No Content
  alice  enregistre avec If-Match "v1"                  → 412 Precondition Failed : la fiche a été modifiée depuis votre lecture
  alice  recharge la fiche (ETag "v2"), refait son prix → 200 OK
  alice  enregistre avec If-Match "v2"                  → 204 No Content
  alice  enregistre sans If-Match                       → 428 Precondition Required : en-tête If-Match obligatoire
  → fiche finale (ETag "v3") : prix 34.90 €, description « Meules coniques en céramique, 40 réglages. »
```

Les deux modifications sont conservées.

## Que faire d'un conflit

Le `412` n'est pas une erreur à masquer : c'est une information pour l'utilisateur. Trois réponses sont possibles, de la plus simple à la plus confortable.

1. **Recharger et recommencer.** On affiche « La fiche a été modifiée par quelqu'un d'autre » et on recharge le formulaire. Simple, mais l'utilisateur perd sa saisie.
2. **Montrer les différences.** On affiche la version actuelle à côté de la saisie, et l'utilisateur choisit champ par champ.
3. **Fusionner automatiquement.** Si les champs modifiés de part et d'autre sont disjoints (Bob la description, Alice le prix), le client réapplique sa modification sur la nouvelle version et renvoie. C'est ce que fait Alice dans la démonstration.

> [!WARNING]
> Ne rejouez jamais automatiquement le même `PUT` avec la nouvelle version sans réappliquer la modification sur les données relues : vous écraseriez la modification de l'autre, exactement comme sans contrôle.

## Variantes

- **La colonne système `xmin`.** PostgreSQL attribue à chaque version de ligne l'identifiant de la transaction qui l'a écrite, lisible par `SELECT xmin`. On peut s'en servir comme version sans ajouter de colonne. Mais elle change aussi lors de modifications qui ne concernent pas l'utilisateur, et elle ne se transporte pas d'une base à l'autre lors d'une migration. Une colonne explicite est plus claire.
- **Un horodatage de modification.** `WHERE modifie_le = $2` fonctionne si l'horloge a une précision suffisante et que deux écritures ne tombent jamais dans la même microseconde. Une version entière n'a pas ces soucis.
- **Une empreinte du contenu.** L'`ETag` peut être un hachage de la représentation. Il ne demande aucune colonne, mais il faut relire et hacher la ligne avant chaque écriture.

Le verrouillage optimiste convient quand les conflits sont rares et qu'un conflit coûte peu. Quand ce n'est plus le cas, on passe au [verrouillage pessimiste](../pessimiste/).
