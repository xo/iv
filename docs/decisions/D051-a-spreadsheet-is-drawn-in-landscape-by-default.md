# D51. A spreadsheet is drawn in landscape by default

Status: Decided.

ivy draws a sheet on the paper that its file gives. A file that gives no
paper takes the paper of `ivy.Config`, and the zero paper is US Letter in
portrait. A table is usually wider than it is tall, so on 2026-11-19 a
maintainer asked to draw a spreadsheet in landscape by default.

- The ivy decoders give `ivy.Letter.Landscape()` as the paper of csv, xlsx
  and xls files, and of an OpenDocument spreadsheet. Any other document
  keeps the zero paper.
- The odf format of ivy holds text documents, spreadsheets and
  presentations, and a decode function does not get the mime type. The
  decoder reads the mime type from the first entry of the zip, which the
  OpenDocument package stores first and uncompressed.
- ivy uses the paper only where the file gives none. A sheet that gives its
  orientation keeps it. An xlsx sheet that gives its own paper size and no
  orientation is in portrait, because ivy reads it so. The `file_example_*` sheets in
  `testdata/ivy` give A4 in portrait, and stay in portrait.
- `TestPaper` in `decoder/ivy` checks each case, with the new
  `testdata/ivy/sales.csv`. `TestIsODS` checks the test of the mime type.
