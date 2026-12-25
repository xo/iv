# D75. The macOS binaries build on an Intel runner

Status: Decided. Amends D15. Amended by D77.

D15 built each macOS binary on a runner of its own architecture, and joined
the two on an arm64 runner. On 2026-12-25 the release of v0.24.6 failed two
times, because GitHub had no arm64 macOS runner free for a job. An Intel
runner was free. A maintainer decided to build arm64 and the universal binary
on Intel runners too.

- Every macOS job of the Release workflow runs on `macos-15-intel`. The C
  compiler of Apple builds for both architectures, and blitz has archives for
  both, so `build.sh -a arm64` makes the arm64 binary there.
- An Intel runner cannot run the arm64 binary, so `build.sh` does not make
  sure that its `--version` is correct. Only the macOS workflow runs `iv` on
  arm64 (D74).
- The jobs install nothing with Homebrew, which builds from source on Intel.
  That took 19 minutes of the release of v0.24.6. The runner has `gtar`, and
  macOS 15 has `sha256sum`.
- Both binaries name macOS 15 as their oldest version, because they build on
  macOS 15. The arm64 binary of v0.24.5 names macOS 26, the version of the
  `macos-latest` runner that built it.
- GitHub ends its Intel runners in 2027. Before then, move these jobs to an
  arm64 runner. The item is in [`BACKLOG.md`](../BACKLOG.md).
