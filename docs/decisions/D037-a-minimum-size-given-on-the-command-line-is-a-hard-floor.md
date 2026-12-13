# D37. A minimum size given on the command line is a hard floor

Status: Decided.

`--min-width` and `--min-height` default to 64. With the defaults, `iv` grows
an image only when it is below both minimums, and only until it reaches one of
them. A 1000x2 banner therefore stays 1000x2, and does not grow to 32000x64.

That rule ignored a minimum that the user gave. `iv --min-width=1000` left a
pie chart of 367x344 at its own size, because it was already taller than the
default minimum height of 64. On 2026-11-11, a maintainer decided that a
minimum given on the command line is forced, whatever the other minimum is.
`iv` grows the image until it reaches each minimum that was given. The default
of a minimum that was not given does not count.

The `set:` option of the `ox` struct tag records whether a flag was given. It
sets `MinWidthSet` and `MinHeightSet` of `ivctx.Config`.

Two rules did not change. The display size is still the hard bound, so an
image does not grow past the terminal. The modes `shrink`, `width` and
`height` still drop the floor that they drop, even a forced one.
