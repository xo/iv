# D58. --page selects a top-level image of a heic or avif file

Status: Decided.

A maintainer noted on 2026-11-20 that `heic/cyberpunk.heic` holds more than
one image. libheif lists 12 top-level images in it, and 2 in
`heic/dome.heic`. libvips loaded the image that `--page` selected, and D56
lost that, because gen2brain/h265 and gen2brain/gav1d decode only the primary
image, which the `pitm` box of the file names.

- `internal/heif` reads the boxes `pitm`, `iinf` and `iref` of the file. An
  image item is top level when it is not hidden, and is not a thumbnail, an
  auxiliary image or a tile of a grid, as libheif reads it. The order is the
  order of `iinf`. `TestParse` checks the list of each test file against the
  list of `heif-info` of libheif 1.21.
- For `--page N`, the decoder gives the codec a copy of the file whose `pitm`
  box names the Nth top-level image. Without `--page`, or with a page past
  the last image, the codec decodes the primary image, as libvips did.
- The frames of an image sequence, such as an animated avif, are not pages
  yet (see `docs/BACKLOG.md`).
