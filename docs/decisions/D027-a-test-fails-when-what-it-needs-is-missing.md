# D27. A test fails when what it needs is missing

Status: Decided. Amends D12. Amended by D34. Amended by D47. Amended by D49. Amended by D56.

A maintainer decided on 2026-10-15 that a test fails, and does not skip, when
an external command, libmagic, a test file or a libvips format is missing. A
test that skips says nothing about the decoder that it was meant to test.

Two tests could not pass that way, and both changed:

- Four strings in `testdata/strings/` fetched live web pages. `TestDecodeURL`
  replaces them. It serves `blitz/sample.html` and `ico/1.ico` from an
  `httptest` server, and covers a page, a redirect and an image, as the four
  did.
- The libvips of MSYS2 has no pdf loader, so the pdf tests skipped on
  Windows. The `poppler` decoder renders a pdf with `pdftoppm` when libvips
  cannot, and CI installs poppler on Windows.

The one exception is a command that CI does not install on an operating
system. `untested` in `ivcmd/decode_test.go` names each one with its reason:
on Windows, LibreOffice and calibre have no MSYS2 package, and binwalk has no
Windows package. CI installs every other command on every runner.
