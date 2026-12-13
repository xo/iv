# D6. iv selects a decoder by the mime type of the content

Status: Decided. Amended by D17.

`6cece88` (2025-01-30), "Rewrite", changed the dispatch from a switch on the
file extension to a switch on the mime type that
`github.com/gabriel-vasile/mimetype` sniffs from the content. `61c78a5`
(2026-06-23) added `--force-mime`, and `ce5809d` treats
`application/octet-stream` as a font when the extension is a font extension.
Both came from issue 5, where `mimetype` did not detect a TTF file.
