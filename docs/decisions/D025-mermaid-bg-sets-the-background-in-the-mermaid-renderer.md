# D25. --mermaid-bg sets the background in the mermaid renderer

Status: Decided.

`--mermaid-bg` did nothing. The background was composited when the mime type
was `text/plain`, and the pipeline only saw the mime type of the svg that the
mermaid decoder hands back. The renderer draws its own background, so the color
now goes to it as the `background` theme variable. The flag has no default, so
each theme keeps its own background, and the default theme is white as before.
By hand, `--mermaid-bg red` gave a red background and `--mermaid-theme dark`
the dark background of the theme. A maintainer decided on 2026-10-15.
