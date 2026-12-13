# D57. The decoders convert colors to sRGB with the icc package of ivy

Status: Decided. Amends D56.

D56 left the colors of a file as they were decoded. On 2026-11-20, a
maintainer asked the ivy session to make its port of moxcms public, and ivy
`c64d600` has it as the package `icc`. `internal/cms` calls it for the
decoders:

- The `heic`, `avif` and `jxl` decoders give the ICC profile of the file, or
  its CICP code points when it has no profile. The `jpeg2000` decoder gives
  the profile of a jp2 file. go-jpeg2000 converts the color spaces of the
  format to sRGB itself.
- The `jpeg` decoder converts a CMYK or YCCK JPEG with the profile in its
  APP2 segments, or with the default CMYK profile of ivy when it has none.
  Before, the Go decoder converted CMYK with a formula and no profile.
- An image in sRGB, or with no color space, is returned as it is. An image
  with the PQ or the HLG transfer of HDR is returned as it is too. The `icc`
  package does no tone mapping, and such an image would look dark.
- The rendering intent is relative colorimetric, the default of libvips. A
  profile that `icc` cannot use leaves the image as it is, with a warning.
- A png and an RGB jpeg keep the bytes of their files (D22), and their
  profiles are not applied. `x/image/tiff` does not decode a CMYK tiff.

`jpeg/rose-cmyk-icc.jpg` is the rose in CMYK with the SWOP profile of colord.
Its decode matches the conversion of lcms to 53.6 dB, where the decode of
the Go formula reached 23.0 dB. `jxl/xyb_p3.jxl`, in DCI-P3, moved from 22.5
dB to 34.7 dB of the conversion of libvips.

The conversion costs time for a file that embeds a profile. A render to
Kitty of `heic/dome.heic`, of 36 megapixels, took 930 ms in place of 590 ms,
and of `avif/precision.avif` 18 ms in place of 9 ms. Both profiles describe
sRGB, so the conversion does not change them (see `docs/BACKLOG.md`).
