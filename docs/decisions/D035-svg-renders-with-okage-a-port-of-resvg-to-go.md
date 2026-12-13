# D35. SVG renders with okage, a port of resvg to Go

Status: Decided. Amends D3.

okage v0.1.0 is a port of resvg 0.49.0 and of tiny-skia to Go, with no cgo. On
2026-11-10, the svg decoder moved from xo/resvg to okage, at the request of a
maintainer, to see whether the slowdown is acceptable. A maintainer decided the
same day to keep okage. The decoder took the name `okage`, in `decoder/okage`,
and its test files moved to `testdata/okage` (D11).

Three things changed:

- okage reads no configuration of fontconfig. Its `svg.Renderer` loads the
  fonts of the system folders and of the home folder on its first render. It
  sets each css generic family, sans-serif too, to the first of its candidate
  families that is installed, and uses the family of serif for a font that is
  not installed. The lists of candidates were in `iv`, and moved to okage
  v0.2.0 at the request of a maintainer, so that the decoder only makes a
  renderer and calls it.
- xo/resvg loaded every font of the system when the package started, for
  `resvg.Default`. Each run of `iv` paid about 30 ms for it, whatever the
  file. okage loads the fonts only when an svg is decoded, in about 78 ms for
  3202 faces.
- okage rounds the size of an svg, as the resvg command does. xo/resvg
  truncated it, so some images are one pixel wider or taller.

The renders of the test files look the same. Of the 10 that were compared,
four have the same pixels, and the others differ in less than 1% of their
pixels.

The measurements ran on 2026-11-10, on an AMD Ryzen 9 9950X, with Go 1.27.3.
`BenchmarkDecode` loads the fonts once, so it measures only the drawing. Each
value is the median of 6 rounds, as the Performance section of `README.md`
says:

| File                            | xo/resvg | okage   | Change |
| ------------------------------- | -------- | ------- | ------ |
| `graphviz/booktest_sqlite3.dot` | 3.24 ms  | 3.99 ms | +23%   |
| `mermaid/flowchart.mmd`         | 38.5 ms  | 39.5 ms | +3%    |
| `okage/choropleth.svg`          | 15.3 ms  | 31.4 ms | +105%  |

A run of the command includes the start of `iv` and the fonts. Each value is
the mean of 15 runs that write a PNG to `/dev/null`:

| File                            | xo/resvg | okage   |
| ------------------------------- | -------- | ------- |
| `png/dice.png`                  | 58 ms    | 30 ms   |
| `okage/rect.svg`                | 108 ms   | 102 ms  |
| `okage/choropleth.svg`          | 137 ms   | 160 ms  |
| `okage/sunburst-book.svg`       | 1242 ms  | 619 ms  |
| `graphviz/booktest_sqlite3.dot` | 111 ms   | 112 ms  |

okage draws paths more slowly than resvg, and a file of many paths, such as
the choropleth, shows it. A build with `GOEXPERIMENT=simd` gave the same bytes
and the same times. A file that is not an svg starts faster, and a file with
much text, such as the sunburst with its Chinese labels, draws in half the
time.
