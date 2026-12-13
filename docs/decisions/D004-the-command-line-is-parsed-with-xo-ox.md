# D4. The command line is parsed with xo/ox

Status: Decided.

`3451594` (2024-12-04) replaced `spf13/cobra` and `spf13/pflag` with
`github.com/xo/ox`. `edb8b3d` added back the short flags that the change lost,
and `be6b7fe` (2025-05-27) moved the version to `ox.VersionString`. The flags
are the `ox` struct tags on `ivcmd.Args`, and `ivctx` registers its own types
with `ox`. Reason not recorded.

ox v0.7.1 came on 2026-11-29. It reads `colors.Color` with no module of its
own, so `iv` no longer imports `github.com/xo/ox/color` (ox D42). It also
reads a `time.Duration` flag as a duration, so `-t 5s` works. Before, `-t`
took a count of nanoseconds.
