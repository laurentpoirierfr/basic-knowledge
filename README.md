# Basic Knowledge

Documentation technique sur les connaissances de base, construite avec [Hugo](https://gohugo.io) et le thème [Hugo Book](https://github.com/alex-shpak/hugo-book), présentée comme un livre : un chapitre par domaine, sommaire dans la marge, navigation page précédente / suivante.

Site publié : https://laurentpoirierfr.github.io/basic-knowledge/

## Prérequis

- Hugo **extended** ≥ 0.146
- Go (le thème est chargé comme module Hugo)

## Développement local

```bash
hugo server --buildDrafts
```

Puis ouvrir http://localhost:1313/basic-knowledge/.

## Ajouter du contenu

```bash
hugo new content docs/<section>/<page>.md
```

## Mettre à jour le thème

```bash
hugo mod get -u github.com/alex-shpak/hugo-book
hugo mod tidy
```

## Déploiement

Chaque push sur `main` déclenche le workflow `.github/workflows/pages.yml`, qui construit le site et le publie sur GitHub Pages.
