# D36. One decoder named zuzu draws DOT and Mermaid

Status: Decided. Amends D18.

zuzu (`github.com/xo/zuzu`) is a chart library in Go, with no cgo and no
WebAssembly. It reads DOT and Mermaid, and draws them to an `*image.RGBA`
through okage. On 2026-11-11, a maintainer decided that one decoder named
`zuzu` replaces the `graphviz` and `mermaid` decoders, as `resvg` became
`okage` (D35). `testdata/graphviz` and `testdata/mermaid` merged into
`testdata/zuzu`. The decoder came with zuzu v0.2.0 and okage v0.4.0. zuzu
v0.2.1 fixed a flowchart that it cut off at the bottom, and centered the labels
of a pie.

A maintainer made two more decisions on the same day:

- `iv` bundles the four icon packs of zuzu: fa, mdi, carbon and k8s. The
  binary grew by 4 MB, from 111.9 MB to 115.9 MB.
- `iv` keeps no fallback to xo/mermaid. If zuzu does not draw a Mermaid file,
  the work is an issue for zuzu. zuzu v0.2.0 does not draw an architecture,
  class, entity relationship, mindmap, sequence or state diagram. For these,
  the decoder returns the error of zuzu. Their test files left `testdata`.

The mime detector of the decoder is `zuzu.Sniff`. It returns
`text/vnd.graphviz` for DOT and `text/vnd.mermaid` for Mermaid. The detector
does not claim a file whose first line is `---`. zuzu reads that line as the
front matter of a Mermaid diagram, but a Markdown or a YAML file starts the
same way. A claim would keep such a file from libmagic and from `blitz`. A
Mermaid diagram with front matter routes by its extension.

The extensions `gv`, `dot`, `mmd` and `mermaid` route a file to zuzu when
libmagic types it as any kind of text. libmagic typed a DOT graph that starts
with long comments as `text/html`, and the `blitz` decoder took it. A `.dot`
that is not text is a template of Microsoft Word, and does not match. The
extension also sets the dialect, and `zuzu.Sniff` decides only for a source
with no extension, such as one read from standard input.

On 2026-11-11, a maintainer asked for the test data to hold the most complex
examples of Mermaid, and also examples that zuzu does not draw, as targets for
fixes in zuzu. `testdata/zuzu/broken` holds those. `TestDecodeBroken` fails
when zuzu draws one of them, so that the file moves to `testdata/zuzu`.

`--mermaid-theme dark` sets the dark mode of zuzu, and each other theme sets
the light mode. An unknown theme is an error that names it, as before.
`--mermaid-bg` sets the background through `zuzu.WithBackground` (D25). Both
flags change a Mermaid diagram only, and not a DOT graph.

A maintainer decided that the output of zuzu does not have to match the output
of graphviz or xo/mermaid. A difference in layout, size, color or font is not a
defect. A defect is a part of a diagram that zuzu draws wrongly or does not
draw, such as a node outside the image or two labels that overlap. Such a
defect is an issue for zuzu.

The time of one run of `iv`, the median of 21 runs, on 2026-11-11:

| File                   | Before | zuzu  |
| ---------------------- | ------ | ----- |
| `booktest_sqlite3.dot` | 104 ms | 38 ms |
| `flowchart.mmd`        | 171 ms | 37 ms |
| `pie.mmd`              | 127 ms | 37 ms |
| `gantt.mmd`            | 123 ms | 38 ms |
| `journey.mmd`          | 122 ms | 41 ms |
| `aws.mmd`              | 230 ms | 41 ms |
| `sankey.mmd`           | 148 ms | 56 ms |

On 2026-11-12, `iv` moved to zuzu v0.4.0, which also needs okage v0.4.0.
zuzu now draws the architecture, class, entity relationship, mindmap,
sequence and state diagrams, and seven files moved out of
`testdata/zuzu/broken`. It does not draw a block, C4, gitGraph, requirement or
timeline diagram. The decoder passes `zuzu.WithScale(2)`, so the image is
twice as wide and twice as high as the layout of zuzu. At a scale of 1, the
lines and the text of a diagram are blurred in a terminal.

On the same day, `iv` moved to zuzu v0.5.0, which reads more of the syntax
of Mermaid. Of the files in `testdata/zuzu`, only `gantt-sections.mmd` drew
differently: it gained the bar of a short task that v0.4.0 left out. The
five files in `testdata/zuzu/broken` still fail.

On the same day, `iv` moved to zuzu v0.6.0, which needs okage v0.5.0. zuzu now
draws the block, C4, gitGraph, requirement and timeline diagrams, and the five
files moved out of `testdata/zuzu/broken`. Nine new files took their place,
one for each kind that zuzu does not draw: cynefin, eventmodeling, ishikawa,
kanban, packet, railroad, treeView, venn and zenuml. They come from the same
corpus as the other files. zuzu v0.6.0 also draws edges darker and wider, with
larger arrowheads, and moves apart the labels of edges that end at the same
port. Both changes came from a report on the schema graphs of dbtpl.

On the same day, `iv` moved to zuzu v0.7.0, which draws every kind of diagram
of Mermaid 12.3. The nine files moved out of `testdata/zuzu/broken`, and the
folder was empty. `TestDecodeBroken` and the folder were removed. If a later
version of Mermaid adds a kind that zuzu does not draw, they can come back.

zuzu v0.7.1 fixed the one defect that the nine files showed. In
`venn-styles.mmd`, the texts "REST" and "GraphQL" of one area drew over each
other. zuzu now stacks the texts of an area in one column when one of them is
wider than its cell.

zuzu v0.7.2 came with okage v0.8.0 on 2026-11-15. It embeds IBM Plex Sans as
one collection in WOFF2 (zuzu D34), 958 KB smaller, and fixes marks, axes
and colors of Vega and Vega-Lite. Every test of `iv` passed with it.

zuzu v0.7.3 came on 2026-11-18. It changes no drawing, and requires okage
v0.12.0, the version that `iv` uses with ivy (D49).

zuzu v0.7.5 came on 2026-11-21, with okage v0.20.0 and the ivy commit
f96aae4. It draws the math of KaTeX in the labels of a Mermaid diagram
(D64).
okage now reads fonts with its own copy of go-text, so the module
go-text/typesetting left the `go.mod` of `iv`.

zuzu v0.10.0 came on 2026-11-26, with okage v0.22.1 and ivy v0.3.0. zuzu
lays out a Mermaid graph with a copy of dagre, draws Mermaid in new colors,
and takes the emoji font and the time in its parse (D65).

zuzu v0.11.1 came on 2026-11-29, with okage v0.24.1 and ivy v0.5.1. The
screenshots of Mermaid, Vega-Lite and the svg map did not change. ivy puts
the lines of a Word document closer together, and the screenshot of the
docx file changed with it. ivy v0.5.1 has the same 29 formats as v0.3.0.

zuzu v0.12.0 came on 2026-12-06, with okage v0.26.0 and ivy v0.6.0. The help,
the list of decoders and every screenshot did not change.
