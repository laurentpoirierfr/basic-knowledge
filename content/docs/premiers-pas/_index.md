---
title: Premiers pas
weight: 1
---

Cette section explique comment la documentation est organisée et comment y contribuer.

## Organisation

- Un dossier par domaine sous `content/docs/`.
- Un fichier `_index.md` par dossier pour la page d'accueil de la section.
- Le champ `weight` du front matter fixe l'ordre dans le menu latéral.

## Ajouter une page

```bash
hugo new content docs/premiers-pas/ma-page.md
```

{{< callout type="info" >}}
  Lancez `hugo server` pour voir le rendu en direct sur http://localhost:1313/basic-knowledge/.
{{< /callout >}}
