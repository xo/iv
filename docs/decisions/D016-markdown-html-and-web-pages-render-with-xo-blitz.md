# D16. Markdown, HTML and web pages render with xo/blitz

Status: Decided. Amended by D38.

`b9b637e` (2026-09-12), "blitz: add decoder, replacing markdown", removed the
Markdown decoder, the HTTP decoder and `goldmark`. Before it, Markdown became
a pdf through `goldmark-pdf`, and libvips rendered the pdf. `blitz` renders
Markdown and HTML documents, and `blitz-url` renders an `http` or `https`
argument.
