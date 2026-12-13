# D55. A document is written to a pdf with ivy, as vectors

Status: Decided. Amended by D67.

On 2026-11-19, a maintainer asked to write a pdf with the PDF writer of
ivy. The ivy commit `8bb9f50` has it, in `pdf/pdfenc`. It writes the pages
of a document through okage, with their paths and their images as vectors.
In that commit, the glyphs of the text are paths, so a reader cannot search
or copy the text. Later on that day, `iv` moved to the ivy commit `871c3f6`,
which writes the text as text, in subsets of the fonts that it embeds. The
glyphs of a pdf or a PostScript file are still paths.

- `ivctx.Config.Encoder` names the encoder that writes the output. When it
  is `pdf`, `decoder/ivy` returns the page that it drew, wrapped in a type
  that keeps the document open and writes it with `pdfenc`. For any other
  encoder, the decoder returns the image as before, so that the terminal
  encoder gets the concrete image type that it encodes fastest.
- An encoder can take a decoded image before `ivimg.Prepare` scales and
  composites it, through `encoder.Source`. The `pdf` encoder takes an image
  that has a `WritePDF` method. A document is paper, so `-W`, `-H` and
  `--bg` do not change it.
- The pdf holds every page of the document, or only the page that `--page`
  selects, when `--page` is given.
- Any other image, and a format of ivy with no pages, such as a Visio
  preview, goes on a page with blitz, as before. `--pdf-page` and
  `--pdf-margin` apply only to such an image.
