# D61. Every animated format plays, and --page selects a frame

Status: Decided. Amended by D63.

A maintainer asked on 2026-11-20 for the decoders of gen2brain that were
worth adding. Before, `--animate` played a gif, a lottie and a video, and an
animated png, webp, jpeg xl, or a heic or avif sequence showed its first
frame.

- `decoder.Frames` takes the frames of an animation, each a whole image, with
  their delays. For `--animate`, it returns an `Anim` that plays them.
  Otherwise it returns the frames as a set of images, from which the pipeline
  takes the frame that `--page` selects. A delay that is not positive is a
  tenth of a second, as a browser shows it.
- The `png` decoder decodes an APNG with `pngn.DecodeAll` of gen2brain/pngn,
  when the frames are asked for. A still png keeps the bytes of its file.
- The `webp` decoder decodes with gen2brain/vpx, which is a port of libwebp,
  and replaces the decoder `nativewebp`. Its test files moved to
  `testdata/webp` (D11). The `nativewebp` encoder stays (see D63).
- The `jxl` decoder, and the `heic` and `avif` decoders for a file with one
  top-level image, return the frames of `DecodeAll`, with their colors
  converted (D57). In a heic or avif file with several top-level images,
  `--page` selects an image (D58).
- The `gif` decoder composites its frames for `--page` as for `--animate`.
- `gif/animated.gif` was made again as an APNG, an animated webp and an
  animated jpeg xl, and frames 1, 3 and 6 of each are the same pixels as the
  frames of the gif.
