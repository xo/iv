# D74. The macOS tests run in a workflow started by hand

Status: Decided. Amends D14. Amended by D77.

D14 made the Test workflow run on `macos-latest` for each push and each pull
request. GitHub often has no macOS runner free. The job then ends before it
starts, and the whole run fails, with no fault in the code. The setting
`continue-on-error` does not help, because GitHub fails the run of a job that
gets no runner.

On 2026-12-25 a maintainer decided, for every project, that macOS must not be
able to fail CI.

- The Test workflow has no macOS job. `.github/workflows/macos.yml` runs the
  same build, vet and tests on `macos-latest`, and only a maintainer starts
  it, from the Actions page of the repository.
- The job `Test (no cgo)` runs `go vet ./...` on Linux with `GOOS=darwin`, for
  arm64 and amd64. It finds Go code that does not compile on macOS. It does
  not check the `blitz` decoder, which needs cgo.
- A Test workflow that passes says nothing about the tests on macOS. Run the
  macOS workflow before each release.
- The Release workflow still builds the macOS binaries on macOS runners (D15).
