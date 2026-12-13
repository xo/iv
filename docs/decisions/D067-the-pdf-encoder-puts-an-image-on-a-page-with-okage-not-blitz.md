# D67. The pdf encoder puts an image on a page with okage, not blitz

Status: Decided. Amends D55.

On 2026-12-06, a maintainer asked to move the `pdf` encoder to ivy. Until
then, the encoder put an image that is not a document on a page with
`blitz.EncodePDF`, as `255f953` (2026-09-13) did before ivy had a PDF
writer. So the `pdf` encoder needed cgo, and `decoder/blitz` was not the
only package that did.

- The encoder now writes the page with `github.com/xo/okage/pdf`, the PDF
  writer that the `pdfenc` package of ivy writes with. `iv` already
  requires okage, so no module is added.
- It does not go through `pdfenc`. `pdfenc` writes a page that it cannot
  draw as vectors as one image of the whole page, at the resolution of
  `WithRasterDPI`. An image with a margin would then be resampled, and its
  margin would be pixels too.
- The layout is the layout of blitz. With `--pdf-page fit`, the page is the
  size of the image at 96 pixels to the inch. With `a4` or `letter`, the
  image fills the width of the page inside `--pdf-margin`, and the rows
  that do not fit go on the next page, from its top margin.
- The pdf holds the pixels of each page as they are, with no
  `/Interpolate`, so a reader does not smooth a QR code. blitz composited an
  image with alpha over white. okage keeps the alpha as a soft mask, and a
  reader draws the page over white, so the page looks the same.
- On 2026-12-06, a dice photo, a tux png with alpha, a QR code, a Markdown
  page on A4 and on Letter, and an image of 600x3000 on 4 A4 pages were
  written with both encoders. ivy drew each page of each file the same, to
  the pixel. `TestLayout` and `TestKeepsPixels` in `encoder/pdf` hold the
  layout and the pixels.
- `iv -o out.pdf` of the photo `testdata/jpeg/precision.jpg` took 81 ms in
  place of 65 ms, and wrote 1.56 MB in place of 1.72 MB. Speed is not a
  goal (D2).

Only `decoder/blitz` needs cgo now. D9 holds for it.
