# D41. A lottie draws with the lottie package of okage

Status: Decided.

`iv` drew a lottie with `github.com/xo/lottie`, which runs the ThorVG engine as
WebAssembly. okage v0.6.0 added the package `github.com/xo/okage/lottie`, a
port of the crate velato to Go, which draws as ThorVG does where velato
differs. On 2026-11-12, a maintainer decided that `iv` draws a lottie with it.
The decoder parses the document once, and draws each frame on a new pixmap of
okage, at the size that the frame is shown at.

The pictures match those of ThorVG. Frames 1, 10 and 20 of the three files
in `testdata/lottie`, at 300x300, differ by an RMSE of 0.27% to 0.59%. The
binary is 4.2 MB smaller, because the WebAssembly runtime is gone.

ThorVG took about 230 ms to start in each run of `iv`, and okage starts at
once. One run of `iv` on a file at 1024x1024, the median of 7 runs:

| File          | ThorVG | okage v0.6.0 | okage v0.6.1 |
| ------------- | ------ | ------------ | ------------ |
| `rocket.json` | 251 ms | 236 ms       | 55 ms        |
| `fire.lottie` | 260 ms | 138 ms       | 76 ms        |
| `star.lot`    | 240 ms | 57 ms        | 36 ms        |

One frame took longer to draw. `BenchmarkDecode` drew `rocket.json` at
1024x1024 in 8.4 ms with ThorVG, after ThorVG started, and in 195 ms with
okage v0.6.0. Almost all of the time was in the pixel pipeline of okage,
which composited each layer over the whole canvas. okage v0.6.1 composites
only the part of each layer that has pixels, and the frames did not change.
One frame at 1024x1024, as `iv -v` logs it:

| File          | okage v0.6.0 | okage v0.6.1 |
| ------------- | ------------ | ------------ |
| `rocket.json` | 200 ms       | 18 ms        |
| `fire.lottie` | 100 ms       | 40 ms        |
| `star.lot`    | 26 ms        | 4.5 ms       |

`fire.lottie` spends most of its time on gradients of more than two stops,
which okage draws in its slower pipeline. A frame at 60 fps is on screen for
16.7 ms, so at full size the fire plays slower than its own speed (D19).

On 2026-11-13, the maintainer of okage moved the general code of the decoder
into okage v0.7.0 (okage D44). okage now detects a lottie, lists the
animations of a dotLottie archive, and draws a frame at a size. `iv` keeps
the mime types, the frame that a still shows, `--page`, `--fps` and the loop
that plays the frames. The frames did not change.
