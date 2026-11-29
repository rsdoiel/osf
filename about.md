---
title: osf
abstract: |-
  A library and command line programs for working with FadeIn and Open Screenplay Format (osf) files.
authors:
  - family_name: Doiel
    given_name: R. S.
    id: https://orcid.org/0000-0003-0900-6903


maintainer:
  - family_name: Doiel
    given_name: R. S.
    id: https://orcid.org/0000-0003-0900-6903

repository_code: https://github.com/rsdoiel/osf
version: 0.0.11
license_url: https://www.gnu.org/licenses/agpl-3.0.txt

programming_language:
  - Go >= 1.27.4

keywords:
  - GitHub
  - text markup
  - screen play

date_released: 2026-11-28
---

About this software
===================

## osf 0.0.11

Fade In 4 and later files keep their paragraph types: Style reads the basestyle attribute as well as basestylename (pull request #2), so osf2txt, fadein2osf and scripttool's fadein2* no longer lose the element types of a current Fade In script. Scene headings, characters and transitions are written without emphasis markup, and a scene heading that does not open with INT, EXT, EST or I/E gets Fountain's forcing period. The three source files that still carried the BSD 2-Clause header now carry the AGPL notice. The documentation website is published for the Markdown web: index.md, /.well-known/toc.opml and a Markdown alternate link on each page; the help text of the three programs starts with YAML front matter. Go 1.27.4 is the minimum version.

## Authors

- [R. S. Doiel](https://orcid.org/0000-0003-0900-6903)




## Maintainers

- [R. S. Doiel](https://orcid.org/0000-0003-0900-6903)


A library and command line programs for working with FadeIn and Open Screenplay Format (osf) files.

- [License](https://www.gnu.org/licenses/agpl-3.0.txt)
- [Code Repository](https://github.com/rsdoiel/osf)
  - [Issue Tracker](https://github.com/rsdoiel/osf/issues)

## Programming languages

- Go >= 1.27.4




## Software Requirements

- Go >= 1.27.4
- github.com/rsdoiel/fountain >= 1.0.4
- gopkg.in/yaml.v3 >= 3.0.1


## Software Suggestions

- CMTools >= 0.0.45b
- Pandoc >= 3.9
- GNU Make >= 3


