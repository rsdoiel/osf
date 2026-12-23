# Changes

Begun with v0.0.11; earlier releases are described by the `releaseNotes` of their tags in `codemeta.json`.

## v0.0.12 — 2026-12-23

Several of these change what the programs write.

### Fixed

- The title page is written as plain text with Fountain keys, taken from each paragraph's bookmark. Paragraphs without a known bookmark, such as a bare `Written by`, go under `Notes:`. It was bare text, which reads back as action. `FromFountain` keeps `Notes:`.
- `FromFountain` writes centered `> text <` as an `Action` paragraph aligned to the center, and the plain text form writes it back with its markers.

### Changed

- Forcing markers are removed with fountain's `PlainContent`.
- Requires fountain v1.0.6, which recognises transitions and reads the title page, scene headings and dialogue differently; see its change log.
- Go 1.27.5 is the minimum version (was 1.27.4).

## v0.0.11 — 2026-11-28

### Changed

- **The documentation website is published for the Markdown web**, as opml, cmarkfind and cmarkbrowser are. `website.mak` lists the
  pages by name (`PAGE_ORDER`) and builds an HTML page beside each Markdown page with a `<link rel="alternate"
  type="text/markdown">` to its Markdown, `index.md` (a copy of `README.md`, the page a BonBon browser asks for) and
  `/.well-known/toc.opml`, written by the new `toc.bash`; `.nojekyll` keeps GitHub Pages from hiding it. The manual pages and
  the install notes start with YAML front matter so each has a distinct title in the table of contents, and the help text of
  the three programs starts with the same YAML (it started with a pandoc `%` title block that a CommonMark reader shows as
  text); `-help` output changes accordingly. `links-to-html.lua` rewrites only links to the site's own pages. Links inside the
  Markdown pages are `.md` links (`user_manual.md` linked to pages that do not exist, among them `txt2osf.html` for fadein2osf;
  `testdata.md` began with JSON front matter and linked to `fountain.io` as a relative path). `site_test.go` keeps it so.
- Go 1.27.4 is the minimum version (was 1.27.3): the release is built with 1.27.4, and `check-go-version` requires the minimum to be the highest Go the release is built with.
- **Fade In 4 and later files keep their paragraph types** (pull request #2, Dimitris Apostolou). Fade In 4+ saves
  `document.xml` as `version="40"` and puts each paragraph's type in `<style basestyle="..."/>`; `Style` only mapped
  `basestylename` (OSF 2.0 and the older Fade In files), so every paragraph of a current file came back unstyled and `osf2txt`,
  `fadein2osf` and scripttool's `fadein2*` lost all element types. `Style` gains `BaseStyle` and a `Base()` method returning
  whichever attribute is set; `Para.String` uses it. A 94-page Fade In 5.0.15 script that read as 137 scene headings and 137
  actions now reads back as 138 scene headings, 462 characters, 499 dialogue and 183 parentheticals, with no text lost.
- **Scene headings, characters and transitions are written without emphasis markup**, so Fade In's bold scene headings are no
  longer read as `**EXT. ROAD**` and lost as headings. A scene heading that does not open with INT, EXT, EST or I/E gets
  Fountain's forcing `.` (for example `.ΕΞΩ. ΔΡΟΜΟΣ - ΜΕΡΑ`); `FADE IN:`, `THE END` and `LA FIN` are left alone. New
  `basestyle_test.go`.
- **The licence is the GNU Affero General Public License, version 3 or (at your option) any later version, throughout.**
  `LICENSE` and `codemeta.json` already said so, but `osf.go`, `osf_test.go` and `fromfountain.go` still carried the BSD
  2-Clause header. The headers now carry the AGPL notice.
