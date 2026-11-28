---
title: "1. Premiers pas"
weight: 1
---

# Chapitre 1 — Premiers pas

Ce chapitre explique comment le livre est organisé et comment y contribuer.

## Organisation

- Un dossier par chapitre sous `content/docs/`.
- Un fichier `_index.md` par dossier pour l'ouverture du chapitre.
- Le champ `weight` du front matter fixe l'ordre dans le sommaire.
- Le titre commence par le numéro du chapitre (`1. Premiers pas`) pour que le sommaire se lise comme celui d'un livre.

## Ajouter une page

```bash
hugo new content docs/premiers-pas/ma-page.md
```

> [!NOTE]
> Lancez `hugo server` pour voir le rendu en direct sur http://localhost:1313/basic-knowledge/.
