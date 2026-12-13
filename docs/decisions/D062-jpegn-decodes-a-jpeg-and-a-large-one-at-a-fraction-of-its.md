# D62. jpegn decodes a JPEG, and a large one at a fraction of its size

Status: Decided. Amends D22.

A maintainer asked on 2026-11-20 to adopt `gen2brain/jpegn` after the
animations, if a benchmark showed that it pays off. jpegn is a pure Go JPEG
codec with SIMD. It reads what `image/jpeg` reads, and can decode at 1/2,
1/4 or 1/8 of the size inside the inverse transform.

- `ivimg` decodes a JPEG with jpegn. A JPEG that is not scaled still goes to
  the terminal as the bytes of its file (D22).
- `ivimg.Reducer` is an image that can decode itself at a smaller size.
  `ivimg.Resize` scales a `Reducer` that is made smaller from its reduced
  decode. The JPEG of `ivimg` decodes at the smallest fraction that is still
  at least the size that it is shown at.
- To fit 1920x1200, a JPEG of 6016x6016 took 165 ms in place of 837 ms with
  `image/jpeg`, and one of 4000x3000 took 112 ms in place of 315 ms. jpegn at
  full size took 623 ms and 237 ms. The result matches the decode at full
  size to 47 dB and 48 dB.
