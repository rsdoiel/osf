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
version: 0.0.12
license_url: https://www.gnu.org/licenses/agpl-3.0.txt

programming_language:
  - Go >= 1.27.5

keywords:
  - GitHub
  - text markup
  - screen play

date_released: 2026-12-23
---

About this software
===================

## osf 0.0.12

Conversion fixes between Fountain and Open Screenplay Format, some of which change what is written. The plain text form writes the title page with Fountain keys taken from each paragraph's bookmark, so it is not read back as action. FromFountain writes centered text as a centered Action paragraph, keeps Notes on the title page and removes forcing markers with fountain's rules. Requires fountain 1.0.6, which reads some scripts differently: transitions are now recognised. Go 1.27.5 is the minimum version.

## Authors

- [R. S. Doiel](https://orcid.org/0000-0003-0900-6903)




## Maintainers

- [R. S. Doiel](https://orcid.org/0000-0003-0900-6903)


A library and command line programs for working with FadeIn and Open Screenplay Format (osf) files.

- [License](https://www.gnu.org/licenses/agpl-3.0.txt)
- [Code Repository](https://github.com/rsdoiel/osf)
  - [Issue Tracker](https://github.com/rsdoiel/osf/issues)

## Programming languages

- Go >= 1.27.5




## Software Requirements

- Go >= 1.27.5
- github.com/rsdoiel/fountain >= 1.0.6
- gopkg.in/yaml.v3 >= 3.0.1


## Software Suggestions

- CMTools >= 0.0.45b
- Pandoc >= 3.9
- GNU Make >= 3


