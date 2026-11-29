# Articles à rédiger

Ce livre centralise les connaissances de base de la conception de systèmes IT :
modélisation, patterns, stockage, exposition d'API.

Le livre est organisé en parties : `content/docs/donnees/` (I), `content/docs/echanges/` (II),
`content/docs/architecture/` (III) et `content/docs/annexes/`.
Numérotation par partie, stable : chapitres I.1, I.2…, II.1…, pages I.3.2 (page 2 du chapitre I.3),
annexes A, B… Un nouveau chapitre prend le numéro suivant dans sa partie ; aucun autre ne change.

Ce fichier n'est pas publié (il est hors de `content/`). Cocher un article quand
il est fusionné dans `develop`. Schémas en SVG, rangés à côté de la page
qui les utilise, avec un style clair et un style sombre.

## En cours

## À faire

### Partie I — Données et cohérence


### Partie II — Échanges entre systèmes


### Partie III — Architecture


## Fait

- [x] **Composition et agrégation : du modèle UML au stockage et aux API**
  (chapitre I.1, `content/docs/donnees/composition-agregation/`)
  - [x] Concept fil rouge : commande en ligne (Commande ◆ Ligne, ◆ Adresse ; Catégorie ◇ Produit)
  - [x] I.1.1 En UML : définitions, notation, cycle de vie, agrégat DDD
  - [x] I.1.2 Stockage : SQL relationnel vs base document
  - [x] I.1.3 Exposition : REST, GraphQL, gRPC
  - [x] Relecture, puis fusion dans `develop`
- [x] **Choisir une clé : technique ou fonctionnelle, UUID ou autre**
  (chapitre I.2, `content/docs/donnees/choix-cle/`)
  - [x] Fil rouge : la boutique du chapitre I.1 (e-mail, EAN, numéro de commande)
  - [x] I.2.1 Technique ou fonctionnelle
  - [x] I.2.2 Formats : séquence, UUID v4/v7, ULID, Snowflake, ObjectId
  - [x] I.2.3 Lecture et recherche, avec mesure PostgreSQL 18 (`bench.sh`)
  - [x] Relecture, puis fusion dans `develop`
- [x] **Transactions et niveaux d'isolation** (chapitre I.3, `content/docs/donnees/transactions/`)
  - [x] I.3.1 Ce qu'est une transaction : ACID dans la boutique
  - [x] I.3.2 Les anomalies : vente du dernier article, code promo, rapport
  - [x] I.3.3 Niveaux d'isolation et remèdes, avec démonstration PostgreSQL
  - [x] Relecture, puis fusion dans `develop`

- [x] **PostgreSQL, l'outil de ce livre** (annexe A, `content/docs/annexes/postgresql/`)
  - [x] Pourquoi PostgreSQL : open source, standard, extensible
  - [x] Relationnel et document (`jsonb`) dans la même base
  - [x] Une base, plusieurs usages : plein texte, file de tâches, exclusion, géospatial, vecteurs (démonstration PostgreSQL 18)
  - [x] Limites et quand choisir autre chose
  - [x] Relecture, puis fusion dans `develop`

- [x] **Idempotence et nouvelles tentatives** (chapitre II.1, `content/docs/echanges/idempotence/`)
  - [x] II.1.1 Pourquoi on rejoue : délais, coupures, doubles clics
  - [x] II.1.2 Rendre une opération idempotente : naturelle, clé d'idempotence, déduplication
  - [x] II.1.3 Rejouer sans aggraver : quoi rejouer, délais, plafond, gigue
  - [x] Relecture, puis fusion dans `develop`

- [x] **Le pattern outbox** (chapitre II.2, `content/docs/echanges/outbox/`)
  - [x] II.2.1 La double écriture : pourquoi base + message échoue
  - [x] II.2.2 La table et le relais : ordre, réveil, purge, démonstration Go (`exemples/outbox`)
  - [x] II.2.3 Côté consommateur : au moins une fois, déduplication, CDC
  - [x] Relecture, puis fusion dans `develop`

- [x] **Verrouillage optimiste ou pessimiste** (chapitre I.4, `content/docs/donnees/verrouillage/`)
  - [x] I.4.1 La mise à jour perdue entre deux requêtes
  - [x] I.4.2 Verrouillage optimiste : colonne `version`, `ETag` / `If-Match`
  - [x] I.4.3 Verrouillage pessimiste : `FOR UPDATE`, verrou d'édition avec expiration, que choisir
  - [x] Démonstration Go (`exemples/verrouillage`)
  - [x] Relecture, puis fusion dans `develop`

- [x] **Normalisation et dénormalisation** (chapitre I.5, `content/docs/donnees/normalisation/`)
  - [x] I.5.1 Normaliser : anomalies de mise à jour, formes normales
  - [x] I.5.2 Dénormaliser : copie datée, colonne générée, déclencheur, vue matérialisée, projection
  - [x] I.5.3 Mesurer avant de dénormaliser : banc d'essai PostgreSQL
  - [x] Renuméroter la partie II (6 et 7)
  - [x] Relecture, puis fusion dans `develop`

- [x] **Supprimer ou historiser** (chapitre I.6, `content/docs/donnees/historisation/`)
  - [x] I.6.1 Tracer qui et quand : colonnes `cree`, `modifie`, `supprime` en `jsonb`, déclencheur
  - [x] I.6.2 Supprimer, logiquement ou physiquement : vue, index partiel, RGPD, anonymisation
  - [x] I.6.3 Historiser : table d'historique, état à une date, que choisir
  - [x] Démonstration PostgreSQL 18
  - [x] Relecture, puis fusion dans `develop`

- [x] **Le temps et l'argent** (chapitre I.7, `content/docs/donnees/temps-argent/`)
  - [x] I.7.1 Un instant ou une date : `timestamptz`, `timestamp`, `date`
  - [x] I.7.2 Fuseaux et dates métier : minuit, heure d'été, intervalles
  - [x] I.7.3 L'argent : `numeric` ou centimes, arrondis, répartition
  - [x] Démonstrations : PostgreSQL 18 (temps), Go (argent, `exemples/argent`)
  - [x] Relecture, puis fusion dans `develop`

- [x] **Comment marche un index** (chapitre I.8, `content/docs/donnees/index/`)
  - [x] I.8.1 Ce qu'est un index : B-tree, chemin d'une recherche, types de parcours
  - [x] I.8.2 Index composite : ordre des colonnes, égalité puis intervalle, skip scan
  - [x] I.8.3 Couvrant, partiel, d'expression ; pourquoi un index n'est pas utilisé ; coût
  - [x] Banc d'essai PostgreSQL 18 (2 millions de commandes)
  - [x] Relecture, puis fusion dans `develop`

- [x] **Le jsonb en pratique** (annexe A, pages A.5 et A.6, `content/docs/annexes/postgresql/`)
  - [x] A.5 Table `produit (id, data jsonb)`, index sur les propriétés, requêtes filtrées, plans
  - [x] A.6 sqlc et Go : configuration, requêtes annotées, `data` décodé en structure
  - [x] Programme Go (`exemples/jsonb`), code sqlc généré et vérifié
  - [x] Relecture, puis fusion dans `develop`

- [x] **Synchrone ou asynchrone, commande ou événement** (chapitre II.3, `content/docs/echanges/sync-async/`)
  - [x] II.3.1 L'appel synchrone : disponibilités qui se multiplient, latences qui s'additionnent
  - [x] II.3.2 Commande ou événement : intention ou fait, qui dépend de qui
  - [x] II.3.3 Que choisir : synchrone, asynchrone, 202 Accepted
  - [x] Simulation Go (`exemples/sync-async`)
  - [x] Relecture, puis fusion dans `develop`

- [x] **Faire évoluer une API sans casser ses clients** (chapitre II.4, `content/docs/echanges/evolution-api/`)
  - [x] II.4.1 Ce qui casse un client : compatible ou non, ascendante ou descendante, lecteur tolérant
  - [x] II.4.2 Changer sans casser : expand / contract, versions HTTP, Protobuf, événements
  - [x] II.4.3 Déprécier et retirer : Deprecation, Sunset, mesure, tests de contrat
  - [x] Démonstration Go (`exemples/evolution-api`)
  - [x] Relecture, puis fusion dans `develop`

- [x] **Conventions de nommage** (annexe B, `content/docs/annexes/nommage/`)
  - [x] B.1 Bases de données : tables, colonnes, clés, index, contraintes, migrations
  - [x] B.2 API REST : du modèle UML aux ressources, URL, paramètres, champs, schémas UML → API
  - [x] B.3 Formats et messages : JSON, XML, en-têtes, Protobuf, GraphQL, événements, sujets
  - [x] B.4 Code et outillage : Go, environnement, Kubernetes, images, métriques, git
  - [x] B.5 Vérifier et convertir : expressions régulières et conversions Go testées, requête SQL
  - [x] Relecture, puis fusion dans `develop`

- [x] **Les erreurs d'API** (chapitre II.5, `content/docs/echanges/erreurs-api/`)
  - [x] II.5.1 Les codes HTTP : familles, faute, rejeu, erreurs classiques
  - [x] II.5.2 problem+json (RFC 9457) : type, titre, détail, erreurs par champ, fuites
  - [x] II.5.3 Erreur métier ou technique : modèle Go, traduction unique, journal, gRPC
  - [x] Démonstration Go (`exemples/erreurs-api`)
  - [x] Relecture, puis fusion dans `develop`

- [x] **Cohérence forte ou cohérence à terme** (chapitre III.1, `content/docs/architecture/coherence/`) : crée la partie III
  - [x] III.1.1 Ce que « cohérent » veut dire : base unique, copies, retard, CAP et PACELC
  - [x] III.1.2 Ce que l'utilisateur voit : lire ses écritures, lectures monotones, remèdes
  - [x] III.1.3 Que choisir : fort ou à terme selon le besoin, afficher, mesurer
  - [x] Démonstration : réplication PostgreSQL 18 avec retard, programme Go (`exemples/coherence`)
  - [x] Relecture, puis fusion dans `develop`

- [x] **Saga plutôt que transaction distribuée** (chapitre III.2, `content/docs/architecture/saga/`)
  - [x] III.2.1 Pourquoi pas une transaction distribuée : 2PC et ce qu'il bloque
  - [x] III.2.2 La saga : transactions locales, compensations, orchestration ou chorégraphie
  - [x] III.2.3 Une saga solide : état persisté, reprise, idempotence, isolation
  - [x] Démonstration Go et PostgreSQL (`exemples/saga`)
  - [x] Relecture, puis fusion dans `develop`

- [x] **Architecture hexagonale** (chapitre III.3, `content/docs/architecture/hexagonale/`)
  - [x] III.3.1 Le problème : le handler qui fait tout
  - [x] III.3.2 Ports et adaptateurs : domaine, ports, adaptateurs, sens des dépendances
  - [x] III.3.3 Ce que ça apporte, ce que ça coûte : tests, paquets Go, quand ne pas l'utiliser
  - [x] Démonstration Go (`exemples/hexagonale`) : tests du domaine, test d'architecture, mémoire et PostgreSQL
  - [x] Relecture, puis fusion dans `develop`

- [x] **Découper un système** (chapitre III.4, `content/docs/architecture/decouper/`)
  - [x] III.4.1 Monolithe, modules, services : le coût d'une frontière réseau
  - [x] III.4.2 Où couper : métier, contextes délimités, un propriétaire par donnée
  - [x] III.4.3 Couper sans tout casser : frontières vérifiées, API de module, étrangleur
  - [x] Démonstration Go et PostgreSQL (`exemples/decouper`)
  - [x] Relecture, puis fusion dans `develop`

- [x] **Mettre en cache** (chapitre III.5, `content/docs/architecture/cache/`)
  - [x] III.5.1 Pourquoi et où : étages de cache, taux de succès, capacité
  - [x] III.5.2 Les stratégies : cache-aside, lecture et écriture au travers, durée de vie, HTTP
  - [x] III.5.3 Invalider sans se tromper : périmé, course lecteur-écrivain, ruée
  - [x] Démonstration Go et PostgreSQL (`exemples/cache`)
  - [x] Relecture, puis fusion dans `develop`

- [x] **Authentification et autorisation** (chapitre III.6, `content/docs/architecture/authentification/`)
  - [x] III.6.1 Qui es-tu, qu'as-tu le droit de faire : 401 et 403, sessions ou jetons, fournisseur d'identité
  - [x] III.6.2 OAuth 2 et OpenID Connect : rôles, code d'autorisation et PKCE, jetons, portées
  - [x] III.6.3 Les pièges : JWT mal vérifiés, autorisation au niveau de l'objet, RLS PostgreSQL
  - [x] Démonstration Go et PostgreSQL (`exemples/authentification`)
  - [x] Relecture, puis fusion dans `develop`

- [x] **Observer un système** (chapitre III.7, `content/docs/architecture/observer/`) : demandé par l'auteur
  - [x] III.7.1 Les trois signaux : traces, journaux, métriques
  - [x] III.7.2 OpenTelemetry : instrumenter en Go, propager le contexte, relier les journaux
  - [x] III.7.3 Le collecteur : récepteurs, traitements, exportateurs ; masquer, filtrer
  - [x] Démonstration Go et collecteur OpenTelemetry 0.166.0 (`exemples/observer`)
  - [x] Relecture, puis fusion dans `develop`

- [x] **Résilience** (chapitre III.8, `content/docs/architecture/resilience/`)
  - [x] III.8.1 Les pannes partielles : service lent, délais d'attente, contexte
  - [x] III.8.2 Réessayer sans aggraver : attente exponentielle et gigue, tempête de tentatives, coupe-circuit
  - [x] III.8.3 Protéger un service : limitation de débit, cloisons, délestage, dégradation
  - [x] Démonstration Go (`exemples/resilience`)
  - [x] Relecture, puis fusion dans `develop`

- [x] **Tester un système** (chapitre III.9, `content/docs/architecture/tests/`)
  - [x] III.9.1 Que tester, à quel prix : pyramide, tests pilotés par table
  - [x] III.9.2 Une vraie base dans les tests : testcontainers, faux naïf, suite commune
  - [x] III.9.3 Tests de contrat entre services : consommateur, fournisseur, champ renommé
  - [x] Démonstration Go, testcontainers et PostgreSQL (`exemples/tests`)
  - [x] Relecture, puis fusion dans `develop`

- [x] **Migrations de schéma sans interruption** (chapitre I.9, `content/docs/donnees/migrations/`) : avec golang-migrate, demandé par l'auteur
  - [x] I.9.1 Versionner le schéma : golang-migrate, fichiers up et down embarqués, schema_migrations, dirty
  - [x] I.9.2 Les verrous d'une migration : file d'attente, lock_timeout, CONCURRENTLY, NOT VALID
  - [x] I.9.3 Étendre puis contracter : trois versions de l'application, rattrapage par lots
  - [x] Démonstration Go, golang-migrate et PostgreSQL 18 (`exemples/migrations`)
  - [x] Relecture, puis fusion dans `develop`

- [x] **Files de messages en pratique** (chapitre II.6, `content/docs/echanges/files-messages/`) : avec Redpanda, choisi par l'auteur
  - [x] II.6.1 Le journal partitionné : partitions, clé et ordre, groupes de consommateurs
  - [x] II.6.2 Consommer sans perdre ni doubler : position validée après traitement, déduplication
  - [x] II.6.3 Les messages qui échouent : message empoisonné, messages morts, relecture
  - [x] Démonstration Go, franz-go, Watermill et Redpanda (`exemples/files-messages`)
  - [x] Relecture, puis fusion dans `develop`

- [x] **Pagination et recherche dans une API** (chapitre II.7, `content/docs/echanges/pagination/`)
  - [x] II.7.1 Par décalage : coût d'OFFSET, lignes répétées ou sautées
  - [x] II.7.2 Par curseur : condition sur (cree_le, id), tri stable, jeton opaque
  - [x] II.7.3 Filtres, tri et index : index composite, API Go avec jeton suivant
  - [x] Démonstration Go et PostgreSQL 18 (`exemples/pagination`)
  - [x] Relecture, puis fusion dans `develop`
