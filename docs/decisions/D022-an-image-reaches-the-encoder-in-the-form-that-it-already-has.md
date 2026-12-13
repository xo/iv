# D22. An image reaches the encoder in the form that it already has

Status: Decided. Amended by D28. Amended by D33. Amended by D42. Amended by D43. Amended by D56. Amended by D62.

A maintainer asked on 2026-10-15 for this pipeline, after `rasterm` v0.1.18
began to send the bytes that an image holds without an encode. The `ivimg`
package holds it, and every still and every animation frame goes through it the
same way:

- A PNG or a JPEG keeps the bytes of its file. The `png` and `jpeg` decoders
  return a `rasterm.PNG` or a `rasterm.JPEG`. Every path that hands bytes back
  to the pipeline reaches these two decoders: a `data:` URL, an ffmpeg
  snapshot, an image from `blitz-url`, a page of a comic archive and a file
  that `binwalk` extracts. An ffmpeg animation keeps the bytes of each frame.
- libvips keeps the image that it decoded, as a `vips.Image` of iv. It scales
  and composites itself in libvips, and encodes itself as a PNG only when the
  encoder asks for one. The `vips-*` encoders save it from libvips with
  nothing copied. libvips decodes the pixels only then, so it loads from the
  bytes of the input, which the image keeps, and not from a stream of the
  file, which the pipeline closes first. An error that libvips returns then
  is kept by the image, and the encoder entry returns it. Both were found
  when a JPEG XL failed in the encoder, with a warning and a blank image.
  `TestEncodeAfterDecode` covers them.
- `ivimg.Prepare` scales an image to the display size and composites it over
  the background. A step that does not change the pixels returns the image as
  it was. A step that changes the pixels returns an image that holds no
  bytes, so stale bytes cannot reach an encoder. The background is skipped
  for an image that the format says is opaque.
- The encoder decides last, by the protocol. `ivimg.Raw` holds the rules:
  - Kitty gets the bytes of a PNG file, or the PNG of libvips. A JPEG goes as
    RGB, because Kitty cannot take a JPEG. A tight `image.NRGBA` goes as RGBA
    with nothing copied, and an `image.RGBA` goes as RGBA. rasterm encodes
    any other image, such as a paletted gif or a QR code, as a PNG.
  - iTerm gets the bytes of a PNG or a JPEG file. An opaque image that
    libvips holds hides its PNG, and rasterm encodes its pixels as a JPEG.
  - Sixel and half blocks encode the pixels.
  - The `png` and `jpeg` file encoders write the bytes of a file in their
    own format as they are.

  The first form of these rules sent raw pixels for every image without bytes,
  and the PNG of libvips to iTerm. The benchmarks of D26 showed three costs.
  Raw pixels of a paletted gif or a QR code took more time than a PNG, and
  made an output up to 700 times larger. The PNG of libvips took more time for
  iTerm than the JPEG before it, and made an output 8 to 11 times larger. A
  JPEG from libvips was faster still, but the JPEG encoder of libvips fails in
  iv with "Wrong JPEG library version: library is 100, caller expects 80",
  because another libjpeg is linked into the binary. The PNG of libvips uses
  the sub filter, which took less time than no filter for a photo and made a
  smaller file.

  D28 removed the second libjpeg. iTerm now gets an opaque image that libvips
  holds as the JPEG that libvips encodes, which took 3.5 ms for a 896x1080
  photo, where the Go encoder of rasterm takes about 30 ms.

The design went to Gemini and DeepSeek for review. Both found the same risks,
and the code answers each: a raw buffer must be tight before it is sent, a
libvips image needs a close, an alpha scan costs as much as the compositing
that it saves, and some JPEG and PNG files are wrong to send as they are (see
D23).

Raw pixels take less time to encode than a PNG, and the terminal must read 3
to 5 times the bytes, and up to 40 times for a flat image. D33 compresses the
raw pixels that compress well.
