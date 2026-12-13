# D49. xo/ivy draws documents, ebooks and page descriptions in Go

Status: Decided. Amends D27. Amends D28. Amends D34. Amended by D50.

D28 gave the formats of mupdf to four outside commands and one package:
`soffice` of LibreOffice, `ebook-convert` of calibre, `xpstopng` of libgxps,
`pdftoppm` of poppler, and oov/psd. On 2026-11-18, a maintainer asked to
move to xo/ivy, which decodes and draws such formats in pure Go with okage.
ivy had no tag yet, so `iv` requires its pushed commit `e0b710b`. That
commit requires okage v0.10.0 and magic v0.7.0, and `iv` moved to them. Later
on the same day, `iv` moved to the ivy commit `6e838f4`, okage v0.12.0 and
magic v0.8.0. On 2026-11-19, `iv` moved to the ivy commit `72caf3e`, which
requires okage v0.14.0 and magic v0.9.1. Later on that day, `iv` moved to the
ivy commit `8bb9f50`, which requires okage v0.17.0, and then to the ivy commit
`871c3f6`, which requires okage v0.18.0. On 2026-11-20, `iv` moved to the ivy
commit `c64d600`, which has the package `icc` (D57).

`decoder/ivy` registers one decoder for each format of ivy that `iv` takes,
named `ivy-` and the name of the format, from the `Format` value that the
package of the format exports. The decoders `libreoffice`, `calibre`,
`gxps`, `poppler` and `psd` are gone, and CI installs only `ffmpeg`. `iv`
gains CHM, DjVu, EMF and WMF, the previews of camera RAW files, EPS,
iWork, Visio and Publisher, OpenRaster and Krita, and CSV as a table. It
loses WordPerfect, which only LibreOffice read.

- A document with pages draws the page of `--page` over white. It draws at
  `--dpi`, or at the lower resolution that draws the page at the size that
  it is shown at. A page of a raster image (Photoshop, OpenRaster, camera
  RAW) draws at its own size, with its transparent pixels, so that `--bg`
  applies to it as to any other image.
- A document with no pages, such as a Visio drawing, draws its preview that
  is closest to the display size.
- A document lays out its text in the fonts that it embeds, then in the
  fonts of the system. `iv` does not bundle the fonts module of ivy, which
  holds fonts with the metrics of the fonts of Office, because it adds about
  10.9 MB.
- A decoder does not register a generic mime type, such as `text/csv` or
  `application/zip`, which would claim every file of that type. The
  pipeline routes such a file by its extension. A compound file of Office
  97 to 2003, which libmagic types as `application/x-ole-storage`, is
  routed by its extension too. A table with no extension, as from a pipe,
  is a CSV.
- Each decoder of ivy comes before libvips, which still draws a pdf that
  ivy cannot. blitz keeps HTML, Markdown and text, and the archives decoder
  keeps the comic archives, because ivy does not read CBR.

`testdata/calibre`, `gxps`, `libreoffice` and `psd` became `testdata/ivy`.
Each office document, ebook, XPS and Photoshop file of the test data draws
close to the old output, and the Photoshop files keep the same alpha. ivy
cannot draw a WMF image in `file-sample_100kB.doc`, so the page has no chart
and `iv` warns that it is drawn in part. The cover of `sample.epub` has a
white strip at its right side, where the page is wider than the cover.

One page, at a display of 1200x1200, as one run of `iv`:

| File | Before | ivy |
| --- | --- | --- |
| `file-sample_100kB.docx` | 505 ms | 142 ms |
| `sample.epub` | 1619 ms | 155 ms |
| `example.xps` | 845 ms | 99 ms |
| `file-sample_150kB.pdf` | 53 ms | 73 ms |

The release build went from 99.81 MB to 117.51 MB. ivy adds 8.25 MB of code,
okage, golang.org/x/image and golang.org/x/text add 3.6 MB, and the tables
of the runtime grow with the code.
