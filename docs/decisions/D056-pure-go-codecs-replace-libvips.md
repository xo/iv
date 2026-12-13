# D56. Pure Go codecs replace libvips

Status: Decided. Amends D5. Amends D8. Amends D9. Amends D22. Amends D27. Amended by D57.

On 2026-11-20, a maintainer asked to replace libvips with pure Go packages,
many of them written with coding agents in 2026, and to measure them against
libvips first. The maintainer chose to drop FITS, NIfTI and JPEG XS, which
have no maintained pure Go package, and to keep OpenEXR, Radiance HDR, PFM,
MATLAB and the file format of libvips.

| Decoder    | Encoder    | Package                                     |
| ---------- | ---------- | ------------------------------------------- |
| `heic`     | `heic`     | `github.com/gen2brain/h265`                 |
| `avif`     | `avif`     | `github.com/gen2brain/gav1d`                |
| `jxl`      | `jxl`      | `github.com/gen2brain/jxl`                  |
|            | `vpx`      | `github.com/gen2brain/vpx`, a lossy webp    |
| `jpeg2000` | `jpeg2000` | `github.com/mrjoshuak/go-jpeg2000`          |
| `exr`      |            | `github.com/mrjoshuak/go-openexr`           |
| `hdr`      |            | `github.com/mdouchement/hdr`, HDR and PFM   |
| `matlab`   |            | `github.com/scigolib/matlab`                |
| `vipsfile` |            | written in `iv`                             |
|            | `tiff`     | `golang.org/x/image/tiff`                   |
|            | `gif`      | `image/gif`                                 |

- The test files come from the test data of these packages, or were made
  from `png/rose.png`. `testdata/README.md` names each one.
- `vips/`, `decoder/vips`, `encoder/vips` and `--vips-concurrency` are gone.
  So are `ivimg.Resizer`, `ivimg.Flattener` and `ivimg.JPEGEncoder`, which
  only the image of libvips implemented, the `ErrUnsupportedFormat` errors,
  the `unsupported` map of `ivcmd/decode_test.go`, and
  `TestEncodeAfterDecode`. The `bmp` decoder no longer hands a bitmap that it
  cannot read to libvips.
- `iv` is still cgo code, because blitz is. CI installs fontconfig and
  freetype on Linux, nothing on macOS, and gcc on Windows. The Go cache of CI
  no longer has the flags of libvips in its key.
- `internal/scrgb` encodes the linear light of OpenEXR, Radiance HDR, PFM
  and a float `.v` file as sRGB, and clips it, as libvips did.
- The `exr` decoder takes the color out of the alpha, as OpenEXR stores it.
  libvips read OpenEXR through ImageMagick, which did not, and drew a file
  with only a G channel in gray. `exr/rose.exr` matches its source to 90 dB
  with the new decoder, and to 17 dB with libvips.
- The PFM reader of mdouchement/hdr returns the rows from the bottom up, as
  the file stores them, and stops at a comment line, which libvips writes.
  The `hdr` decoder turns the rows over and skips the comment.
- `iv` routed only an `image/` mime type to libvips, so it never drew a
  MATLAB file. scigolib/matlab v0.3.19 reads version 5, and returns each array
  of a version 7.3 file with one dimension, so a version 7.3 file has no
  image (see `docs/BACKLOG.md`).
- The decoders do not convert colors with an ICC profile or the CICP values
  of a file, as libvips did. ivy has the code, but not in a package that `iv`
  can import (see `docs/BACKLOG.md`).
- The tag v1.5.12 of go-jpeg2000 on GitHub differs from the code that the
  checksum database recorded, so `go get` with `GOPROXY=direct` fails. The
  module proxy serves the recorded code.

On 10 files that both read, a render to Kitty took 0.88 times as long as
with libvips, a render to iTerm 1.29 times, and a render to Sixel the same.
Encoding a photo in 9 formats took 1.33 times as long. The Measures section
of `README.md` has the numbers.
