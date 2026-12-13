# D60. The verbose output holds all of the metadata of an image file

Status: Decided.

A maintainer asked on 2026-11-20 that `-v` show the metadata that each image
format holds, with no field left out, and asked whether a known Exif package
could do it.

- `internal/meta` reads the file with `github.com/bep/imagemeta`, which Hugo
  uses. It reads every Exif, IPTC and XMP tag of a JPEG, TIFF, PNG, WebP,
  HEIC, AVIF or JPEG XL file and of a DNG, CR2, NEF, ARW or PEF file, and the
  size and the frame count, and is tested against `exiftool -n -json`. Its
  format detection is not implemented, so `iv` gives the format from the mime
  type, or from the extension of a camera RAW file. A JPEG XL file can hold
  its metadata compressed with brotli, which `andybalholm/brotli` reads.
- The package adds what imagemeta does not read: the `tEXt`, `zTXt` and
  `iTXt` chunks of a PNG, the COM segments of a JPEG, the comment extensions
  of a GIF, and the description of an ICC profile in a JPEG, a PNG and a
  WebP. A text chunk is read as UTF-8 when it is valid UTF-8, because many
  programs write UTF-8 where the format says Latin-1.
- Each tag is written as it is, with its source and its IFD or namespace,
  and bytes in hexadecimal. The GPS tags are written too, as the maintainer
  asked.
- `internal/cms` names the profile that it converts with, as in "converted
  to sRGB with the profile "SWOP TR003 Coated"".
- An Exif reader of its own would take about 200 lines for the common
  fields, and the tag tables of exiftool for all of them, so `iv` did not
  write one.
- The test files `sunrise.*` of bep/imagemeta hold full Exif, IPTC and XMP,
  and the test checks a tag of each source.
