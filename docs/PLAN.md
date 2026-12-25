# iv Plan

This document holds the plan for `github.com/xo/iv`. The decisions are in
[`decisions/`](decisions/README.md), one file each (D70). The open questions
for the maintainers are at the end of this file.

## Purpose

`iv` is a command-line image viewer. It draws an image in the terminal with
Sixel, iTerm or Kitty graphics. It opens most things that hold a picture:
images, vector graphics, diagrams, documents, video, audio cover art, fonts,
the icons in a Windows executable, and command line arguments such as a
`data:` URL or a `WIFI:` code. It can also write the result to a file instead
of the terminal.

`iv` is for viewing. It is not an image editor and it is not a text-mode
renderer (D1). Speed is not a goal (D2).

## Current state

This is the state of 2026-12-13, after D70.

- The repository is `github.com/xo/iv`, and so is the module (D69).
- One package for each format registers a decoder or an encoder from `init`,
  and a pipeline in `decoder` runs them (D10). `iv --list` names each one.
- `iv` selects a decoder by the mime type that xo/magic, a port of libmagic
  to Go, finds in the content (D6, D17).
- An image reaches the encoder in the form that it already has: the bytes of
  its PNG or JPEG file, until a step changes its pixels (D22, D30). A large
  JPEG is decoded at a fraction of its size when it is scaled down (D62). `ivimg.Prepare` scales and composites stills and
  animation frames alike.
- Pure Go codecs decode HEIC, AVIF, JPEG XL, JPEG 2000, OpenEXR, Radiance
  HDR, PFM and MATLAB files, and encode AVIF, HEIC, JPEG XL, JPEG 2000, TIFF,
  WebP and GIF. libvips is gone, and blitz is the only C code (D56). The
  `icc` package of ivy converts their colors, and those of a CMYK JPEG, to
  sRGB (D57). `--page` selects an image of a heic or avif file, and `-v`
  says which image of a dynamic wallpaper of macOS it is (D58, D59). `-v`
  writes all of the metadata of an image file (D60).
  blitz draws Markdown, HTML and web pages (D16). zuzu draws
  DOT graphs, Mermaid diagrams and Vega charts (D36), with the math of KaTeX
  (D64). xo/ivy draws office documents, ebooks, PDF, XPS, Photoshop files,
  LaTeX and other formats, and asks
  for a missing password (D49, D50, D51). A document that ivy opens is
  written to a pdf as vectors (D55), and any other image goes on a page with
  the PDF writer of okage, which ivy writes with (D67).
- Two decoders run an external command from `$PATH` (D7): `ffmpeg` and `tag`
  run `ffmpeg` and `ffprobe`.
- `iv` plays an animated gif, png, webp or jpeg xl, a heic or avif sequence,
  a lottie or a video, and `--page` selects a frame (D19, D42, D43, D61).
- CI tests and lints each push on Linux amd64 and arm64 and on Windows (D14,
  D29). A maintainer starts the tests on macOS by hand (D74). A version tag
  builds a release for Linux, macOS and Windows (D15, D32, D53, D75).
  Scheduled workflows keep the AUR packages and the Homebrew formula in the
  `xo/homebrew-xo` tap current (D52, D66, D69).
- `go test -race -timeout 30m ./...` passes, and fails when a command or a
  file that a test needs is missing (D27). `./test.sh` draws each file in
  `testdata/` (D11). The benchmarks in `ivcmd` compare releases (D26).

## Direction

No document states a direction beyond the work in [`BACKLOG.md`](BACKLOG.md).
Ask a maintainer before you start a new format or a new feature that is not in
that list.

## Open questions for the maintainers

1. Windows builds under UCRT64 because mupdf needed it (D14). mupdf is gone
   (D28). Does Windows still need UCRT64? Nothing has tested MINGW64.
2. CI installs the decoder commands on every runner (D27), and the first run
   can show a libvips format or a package that a runner does not have. Each
   one is then either installed or added to `untested` with its reason.
