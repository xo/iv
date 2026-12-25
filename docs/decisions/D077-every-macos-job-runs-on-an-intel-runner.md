# D77. Every macOS job runs on an Intel runner

Status: Decided. Amends D74. Amends D75.

D74 ran the macOS tests on `macos-latest`, which is an arm64 runner. On
2026-12-26 the maintainers decided, for every project, to use
`macos-15-intel` in its place, because GitHub is always short of arm64 macOS
runners. D75 did this for the Release workflow.

- `.github/workflows/macos.yml` runs on `macos-15-intel`. A maintainer still
  starts it by hand.
- Nothing runs `iv` on Apple silicon now. For arm64, CI only runs `go vet` on
  Linux with cgo off, and the Release workflow only builds the binary. A fault
  that shows only on arm64 reaches a user first.
- Homebrew has no built package of ffmpeg for macOS on Intel. The workflow
  builds ffmpeg from the source of its release, with no other library, and
  makes sure that the archive has the expected SHA-256.
