# Backlog

This document lists work that is known and not done. Each item names where
it came from.

A decision is not a backlog item. It goes in a file of its own in
[`decisions/`](decisions/README.md) (D70). When an item here is done, delete
it, and record in `decisions/` anything that was decided on the way.

On 2026-11-19, GitHub had no open issue and no open pull request for `iv`, and
the code had no `TODO` or `FIXME` comment. The items below come from the other
sources that each one names.

## Formats

### Apply the profile of a png, an RGB jpeg and a tiff

Source: D57. A png and an RGB jpeg keep the bytes of their files, so that a
terminal gets them as they are (D22), and their ICC profiles are not
applied. Converting them makes new pixels, which costs the bytes. The Go
tiff decoder gives no profile, and does not decode a CMYK tiff.

### Skip a profile that describes sRGB

Source: D57. A file that embeds a profile of sRGB, as many cameras and
phones write, is converted to sRGB, which changes nothing. For
`heic/dome.heic`, of 36 megapixels, that costs 340 ms. The `icc` package of
ivy has no way to tell that a profile is sRGB. Ask for one, and skip such a
profile in `internal/cms`.

### Tone map an HDR image

Source: D57. The `icc` package of ivy does no tone mapping, so an image with
the PQ or the HLG transfer is shown as it was decoded, and its colors are
wrong. An OpenEXR, Radiance HDR or PFM file is clipped at white.

### Read a MATLAB file of version 7.3

Source: D56. scigolib/matlab v0.3.19 opens a MAT-file of version 7.3, but
returns each array with one dimension, even an array that it wrote itself
with two. The `matlab` decoder then finds no image. Report it to
scigolib/matlab, and add a test file of version 7.3 when it is fixed.

### Write alpha in a JPEG XL, and more than 8 bits in an AVIF

Source: D56. The `jxl` encoder of gen2brain/jxl drops alpha, and treats each
image as sRGB. The `avif` encoder of gen2brain/gav1d writes 8 bits.
KarpelesLab/goavif writes 10 and 12 bits, but is young. Use a newer release
of either when it closes the gap.

### Support glTF and other 3D models

Source: `notes.txt`, a local file that is not tracked. Nothing decodes a 3D
model today.

### Give a TeX document its fonts, its classes and its folder

Source: D64. `iv` gives the latex format of ivy no TeX files, so a document
draws in the Go fonts, with no class or package, and with no file that
`\input` or `\includegraphics` names. Three changes can follow, and a
maintainer must decide each one:

1. Import `github.com/xo/ivy/fonts` and give `fonts.TeX()` to the field
   `TeX` of `ivy.Config`, so that a document draws in Latin Modern, as TeX
   draws it. The module adds about 14.1 MB to `iv`.
2. Give the field `TeX` the tree of an installed TeX distribution, such as
   the folder that `kpsewhich -var-value TEXMFDIST` names, so that a
   document reads its classes and its packages.
3. Open a document with `latex.WithDir` and the folder of the file, so that
   it reads its figures and its `\input` files, as a Vega spec reads its
   data only from its own folder (D44).

### Add test files for ten ivy formats

Source: a review of the documents on 2026-11-19. `testdata/ivy` holds no
file for the formats camera, chm, djvu, emf, iwork, ora, pptx, ps, pub and
vsdx, so no test draws them. Add a small file for each, with its source and
license in `testdata/README.md`.

ivy v0.6.1 draws the pages of a binary Visio file and of a Publisher file,
and not only a preview. `decoder/ivy` still describes the two formats as
"Visio previews" and "Publisher previews". With a test file for each, make
sure that `iv` draws the pages, and change the descriptions.

### Keep the PNG bytes in an icon

Source: found while writing D22. An ico or icns file holds each large icon as
a PNG, and the `ico`, `icns` and `winres` decoders decode those through other
packages, which keep no bytes. The terminal encoder then sends raw pixels in
place of the PNG.

## Builds

### Publish iv to apt.xoxo.sh and rpm.xoxo.sh

Source: a request of a maintainer on 2026-12-19, through the zuzu session,
and D71. Every `xo` command shares one apt repository at
`https://apt.xoxo.sh` and one rpm repository at `https://rpm.xoxo.sh/`. zuzu
publishes there (zuzu D65). The workflows `apt.yml` and `rpm.yml` of usql
assume one command for each bucket, and delete the packages of the other
commands, so do not copy them.

On 2026-12-19, the zuzu session reported a design for the shared buckets that
a maintainer approved, staged in xo/zuzu:

- In the apt bucket, each command writes and deletes only its own folder
  `pool/main/X/COMMAND`, and builds the index over the whole pool.
- In the rpm bucket, each command uploads and deletes only the files that
  match `COMMAND-[0-9]*.rpm`, and never deletes repodata.

When xo/zuzu has these workflows on its main branch, copy them from there.
Give them cron minutes that no other command uses. zuzu uses 17, 27 and 37,
usql uses 33, 43 and 53, and `iv` uses 23 and 33.

The packages of `iv` differ from those of zuzu in two ways:

- The binary of `iv` is not static. Its packages depend on fontconfig,
  libgcc and glibc 2.39 or later.
- The archives of `iv` hold the binary and `LICENSE`, and no folder
  `licenses`.

### Lower the glibc floor below 2.39

Source: D71. The Linux binaries need glibc 2.39, so they do not start on
Debian 12 or on RHEL 9. `libblitz1.a` of blitz calls `__isoc23_sscanf` and
`__isoc23_strtol`, so `iv` needs glibc 2.38 at least. Ask blitz to build its
archives without them. Then build the Linux binaries in a container with an
older glibc, and lower `GLIBC_FLOOR` in the Release workflow.

### Stop installing curl for ffmpeg on Windows

Source: the Windows job of the Test workflow failed on 2026-12-13. The
`avformat` DLL of the msys2 ffmpeg 9.1-2 links `libcurl-4.dll`, but the
package does not depend on curl. Until 2026-12-10, curl came in through
llama.cpp. Without it, Windows loads the libcurl of Strawberry Perl from the
PATH of the runner, and ffmpeg stops with 0xc0000139. The Windows job now
installs curl itself. When the ffmpeg package depends on curl, remove it.

### Try MINGW64 on Windows

Source: D28. Windows builds under UCRT64 because the mupdf of go-fitz called
`__intrinsic_setjmpex`, which only the UCRT runtime has. mupdf is gone, and
nothing has tested MINGW64 since. This is open question 1 in `PLAN.md`.

### Remove the flag that allows a duplicate symbol on Windows

Source: D35. `decoder/blitz/link_windows.go` passes
`-Wl,--allow-multiple-definition`, because the rust archives of blitz and
resvg each held the runtime of rust. resvg is gone, so blitz is the only rust
archive. Remove the flag, and make sure that the Windows job of CI still
links.
