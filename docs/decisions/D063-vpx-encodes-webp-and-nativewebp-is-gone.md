# D63. vpx encodes webp, and nativewebp is gone

Status: Decided. Amends D61.

D61 moved the decoding of webp to gen2brain/vpx and kept the `nativewebp`
encoder, which then was the only use of `github.com/HugoSmits86/nativewebp`.
A maintainer asked on 2026-11-20 to drop it.

- `encoder/webp` registers `webp`, which writes a webp with no loss, as
  `nativewebp` did, and `webp-lossy`, which replaces the encoder `vpx`.
  `--out` selects `webp` for the webp extension, because it comes first by
  name.
- For the photo of `BenchmarkEncode`, `nativewebp` took 249 ms for 791 KB,
  and vpx with no loss took 276 ms for 731 KB. The file of vpx decodes to the
  same pixels as the photo.
- `--encoder nativewebp` is now `--encoder webp`, and `--encoder vpx` is now
  `--encoder webp-lossy`.
