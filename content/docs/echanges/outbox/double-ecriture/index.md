---
title: "II.2.1 La double écriture"
weight: 1
aliases:
  - /docs/outbox/double-ecriture/
---

# II.2.1 La double écriture

Le code le plus naturel valide la commande, puis publie l'événement :

```go
func PayerCommande(ctx context.Context, pool *pgxpool.Pool, nc *nats.Conn, cmd Commande) error {
	if err := enregistrerCommande(ctx, pool, cmd); err != nil { // COMMIT
		return err
	}
	// La commande est validée. Si le processus tombe ici, l'événement n'existera jamais.
	evt, _ := json.Marshal(CommandePayee{CommandeID: cmd.ID})
	return nc.Publish("commandes.payee", evt)
}
```

Il fonctionne presque toujours. C'est précisément le problème : ses échecs sont rares, silencieux, et ne se voient qu'à l'échelle.

## Deux ordres, deux façons d'échouer

![Publier après le COMMIT perd l'événement si le processus tombe entre les deux ; publier avant le COMMIT annonce une commande qui n'existera pas si le COMMIT échoue](pannes.svg)

- **Publier après le `COMMIT`.** Si le processus s'arrête (déploiement, manque de mémoire, panne de la machine) ou si le courtier ne répond pas, la commande existe mais l'événement est perdu. Le client a payé et ne reçoit jamais sa confirmation ; l'entrepôt ne prépare rien.
- **Publier avant le `COMMIT`.** Si la transaction échoue ensuite (contrainte violée, erreur de sérialisation du [chapitre I.3](../../../donnees/transactions/isolation/), panne), l'événement annonce une commande qui n'existe pas. Un message publié ne se reprend pas.

Rejouer la publication en cas d'erreur ne règle rien. Rejouer longtemps bloque la réponse au client, abandonner perd l'événement, et un processus qui s'arrête ne rejoue rien du tout.

## Ce que mesure la démonstration

Le programme [`exemples/outbox`](https://github.com/laurentpoirierfr/basic-knowledge/tree/main/exemples/outbox) passe 1 000 commandes en double écriture. Le courtier simulé refuse 3 % des messages, et le processus s'arrête dans 2 % des cas entre le `COMMIT` et la publication :

```text
mode              commandes  messages reçus  doublons effets appliqués  perdus
double écriture        1000             955         0              955      45
```

45 clients sur 1 000 ont payé sans recevoir de confirmation. Aucune erreur n'a été remontée à l'utilisateur, et rien dans la base ne signale les commandes concernées.

## Pourquoi pas une transaction distribuée ?

La validation à deux phases (*two-phase commit*, XA) coordonne plusieurs ressources dans une même transaction. Elle répond en théorie au problème, mais pas en pratique.

- **Les courtiers courants ne la proposent pas.** NATS, Kafka et la plupart des services gérés ne savent pas participer à une transaction XA avec PostgreSQL.
- **Elle couple la disponibilité.** Si le courtier ne répond pas, la base garde les verrous de la transaction en attente, et les commandes ne passent plus.
- **Son coordinateur est un point de panne.** Une transaction préparée mais jamais terminée reste bloquée jusqu'à une intervention manuelle.

Il faut donc renoncer à écrire à deux endroits à la fois. Le pattern outbox n'écrit qu'à un seul endroit, la base, et publie ensuite, de façon rejouable. C'est l'objet de la [page suivante](../table-relais/).
