# D38. A tall document is drawn whole and cut into pages

Status: Decided. Amends D16.

Before, `blitz` drew a Markdown or HTML document up to 4000 CSS pixels and cut
off the rest. `iv` then shrank the whole image to fit the terminal, so a long
document was too small to read. On 2026-11-12, a maintainer decided that `iv`
draws the whole document and cuts the image into pages itself. A page is as
tall as the display height allows at the scale that fits the display width, so
each page fills the width of the terminal. `iv` cuts at that fixed height, and
does not look for a gap between lines. A document that fits the display is not
cut. `-p N` selects a page, as it does for a pdf.

`ivctx.PageHeight` computes the height of a page. It returns 0, and nothing
is cut, when no display height is set. This is the case for `--out` without
`--height`, and for the modes `none` and `width`.

The renderer of blitz draws at most 65532 pixel rows. It keeps the height in
16 bits and rounds it up to a tile of 4 rows. Before blitz v0.4.5, a taller
render failed with a wrong size or panicked, and since then it is an error
that names the limit. At scale 2, that is 32766 CSS pixels and 600 MB of
pixels. A maintainer chose
to draw a document at scale 2, and to draw it again at scale 1 when it is
taller than that. At scale 1, the same rows hold 65532 CSS pixels. Only a
document taller than that is cut off, with a warning. The README of usql is
36257 CSS pixels tall. It takes two renders, 1.5 seconds, and 41 pages on a
display of 1600x900.
