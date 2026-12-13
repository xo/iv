# D26. Benchmarks compare the releases, and the README holds the numbers

Status: Decided.

A maintainer asked on 2026-10-15 for benchmarks of the decoding, compared with
the earlier releases, in the README. `ivcmd/bench_test.go` holds
`BenchmarkDecode` and `BenchmarkRender`. The second runs the `render` method of
the command, from the file to the terminal graphics in `io.Discard`, with the
protocol that `TERM_GRAPHICS` selects. The method has the same signature from
v0.17.0, so the same file runs against each release. The Performance section of
`README.md` holds the results and the commands that made them.
