# D28. mupdf is removed, and calibre, libgxps, oov/psd and poppler take its formats

Status: Decided. Amends D9. Amends D22. Amended by D49.

A maintainer decided on 2026-10-15 to remove `github.com/gen2brain/go-fitz`,
which linked a static mupdf, from a module of 258 MB. It decoded EPUB, MOBI,
XPS, FictionBook and Photoshop files. Its libjpeg was the second libjpeg in the
binary that broke the JPEG encoder of libvips (D22): with fitz linked, a save
failed with "Wrong JPEG library version", and without it the save works. It was
also why Windows builds under UCRT64 (D14), and why 32-bit targets needed a
stub.

Each format went to the replacement that a maintainer chose:

- EPUB, MOBI, AZW and FictionBook go to the `calibre` decoder, which converts
  a book to pdf with `ebook-convert`. The pdf then renders with libvips, so
  `-p` selects a page. A conversion takes about 1.5 seconds. mupdf rendered
  the XPS test file in about 17 ms. calibre cannot read a MOBI 6 file that has no guide, which is
  why the test file is a MOBI of both types.
- XPS and OXPS go to the `gxps` decoder, which renders a page with
  `xpstopng` of libgxps, in about 300 ms a page at 150 dpi.
- Photoshop files go to the `psd` decoder, which decodes the merged image with
  `github.com/oov/psd`, and hands a file that it cannot read to libvips. The
  two were compared side by side on 2026-10-15. oov/psd matched the source
  image pixel for pixel on an RGB, an RGB with alpha and a CMYK file, in 3.1
  to 18 ms, where the ImageMagick loader of libvips took 3.4 to 65 ms, shifted
  the colors of the CMYK file by 17 to 24 levels and lost the soft edge of the
  alpha. oov/psd failed on a 16-bit file, which libvips then decodes.
