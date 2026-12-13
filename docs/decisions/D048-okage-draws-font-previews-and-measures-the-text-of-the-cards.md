# D48. okage draws font previews, and measures the text of the cards

Status: Decided.

The `fontimg` decoder drew a specimen of a font with
`github.com/kenshaw/fontimg`, on tdewolff/canvas and tdewolff/font.
`internal/font` used canvas too, to find the font of the contact and audio
cards and to measure their text. On
2026-11-15, a maintainer asked to move to okage. The maintainers of okage
agreed that the specimen is part of `iv`, and okage added what it lacked:
`FontDatabase.LoadFontData` reads WOFF, WOFF2 and EOT, and
`FontDatabase.FaceName` reads the strings of the name table (okage D45).
`iv` requires okage v0.8.0, the first release with them.

The decoder loads the font into a font database of its own, so the text
draws in that font alone, and a character that it lacks draws its `.notdef`
glyph. It keeps the specimen of `fontimg`:

- The first line names the typographic family, the typographic subfamily
  (name ID 17) or else the subfamily (2), and the version (5), up to a
  semicolon, after which a font often puts the data of its build. `fontimg`
  named the family of name ID 1, so `Figtree-Italic[wght].ttf` was "Figtree
  Light, Regular Italic", and is now "Figtree, Light Italic".
- The alphabet, the digits and four pangrams at growing sizes follow. In
  `fontimg`, the sample text of a font (19) took the place of all of them,
  so IBM Plex Sans showed only its sample text. A maintainer asked that each
  font show its characters at each size, so the sample text is now one more
  line, after the first.
- A face that draws a line of emoji in color gets that line after the
  characters. A font of emoji, which draws no lowercase letter, gets its
  first line in the font of the cards (`internal/font`), and the line of
  emoji at the sizes of the pangrams. A line that no font draws is left
  out. Noto Color Emoji of zuzu tests it, so its 10.7 MB are not test data.
- A size is in points and the margin in millimetres, at `--font-dpi`, as
  in `fontimg`. Each test font comes out within one pixel of its old size.

`--font-style` and `--font-variant` took the bare integers of canvas, and
`--font-style` changed nothing. `--font-weight`, from 1 to 1000, and
`--font-italic` replace them. They select the weight and the style that okage
shapes with, and set the axes `wght`, `ital` and `slnt` of a variable font.
The default is the weight and the style of the face, so in a collection,
`--page` selects the face. When `--font-weight` is given, the first line
names it.

`internal/font` loads the fonts of the system once, with
`FontDatabase.LoadOSFonts`, as the renderer of okage loads them, and measures
a string with `svg.ShapeText` in the family and the weight that the card
names. `iv` first copied the function of the renderer that loads them. The
maintainers of okage exported it in v0.9.0 (okage D46), and `iv` uses it. Each contact and audio card in `testdata` draws
the same pixels as before. tdewolff/canvas, tdewolff/font and
kenshaw/fontimg left `go.mod`, and the release build went from 107.67 MB to
99.81 MB. `testdata/fontimg` has a WOFF and a WOFF2 of Noto Mono, which draw
the same pixels as its TrueType, and IBM Plex Sans from zuzu, six faces in
one collection in WOFF2. Each of its faces draws the same pixels as the same
face of the collection that `woff2_decompress` gives. `pfb` left the extensions, because nothing
read it.
