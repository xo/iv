# D9. iv is cgo code

Status: Decided. Amended by D28. Amended by D56. Amended by D68.

libvips arrived in `ff44958` (2024-04-11), and from then on `iv` links C
libraries: libvips, mupdf through go-fitz, and fontconfig and freetype for
blitz. The workflows and `build.sh` set `CGO_ENABLED=1`. The README says that
a Go toolchain on its own cannot build `iv`.
