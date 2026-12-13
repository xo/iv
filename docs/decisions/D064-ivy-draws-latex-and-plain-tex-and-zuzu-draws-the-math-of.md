# D64. ivy draws LaTeX and plain TeX, and zuzu draws the math of KaTeX

Status: Decided.

The ivy commit f96aae4 added the package `latex`, a copy of the TeX engine
of go-tex/engine, and zuzu v0.7.5 draws the math of KaTeX in a label of
Mermaid. A maintainer asked on 2026-11-21 for test files of both.

- `decoder/ivy` registers `ivy-latex` for the extensions `tex`, `latex` and
  `ltx`. The engine sets a document in the Go fonts, and its math in STIX
  Two Math, when it has no TeX fonts.
- `iv` gives the engine no TeX files: no fonts, no TeX distribution, and not
  the folder of the document. A document reads no class, package, figure or
  `\input` file, and the engine skips a command that it does not know. The
  three ways to give it those files are an item in `BACKLOG.md`.
- libmagic gives `text/x-tex` to any text with commands of TeX in it, such
  as a Mermaid diagram or a Markdown file with math. A TeX mime type routes a
  file to `ivy-latex` only with a TeX extension, or with no extension, as
  `text/csv` does for `ivy-csv` (D51). libmagic gives `text/plain` to a plain
  TeX file, and its extension routes it.
- The `zuzu` decoder gives each parse the math font of zuzu, STIX Two Math,
  with `zuzu.WithMath`. Without it, zuzu draws a formula as its source, and
  reports an issue. ivy already holds the same font, from okage, so `iv`
  does not grow.
- `testdata/ivy` holds `article.tex` and `plain.tex`, and `testdata/zuzu`
  holds `flowchart-math.mmd` and `sequence-math.mmd`. `TestDecodeMath` in
  `decoder/zuzu` fails when zuzu reports an issue for either diagram.
