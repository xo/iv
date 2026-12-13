# D68. iv builds with cgo off, with no blitz decoder

Status: Decided. Amends D9. Amends D14.

On 2026-12-06, a maintainer asked to leave the blitz decoder out of a
build with cgo off. After D67, `decoder/blitz` is the only package that
needs cgo.

- `decoder/all/blitz.go` imports `decoder/blitz`, with the constraint
  `//go:build cgo && !noblitz`. The go tool sets the tag `cgo` when cgo is
  on. A build with `CGO_ENABLED=0`, or with `-tags noblitz`, does not
  register the `blitz` and `blitz-url` decoders.
- Each file of `decoder/blitz` has the constraint `cgo`, so `go build
  ./...`, `go vet ./...` and `go test ./...` work with cgo off.
- Such a build draws no Markdown, HTML or web page, and opens no `http` or
  `https` url, because `blitz-url` opens them. A Markdown or HTML file is
  `not supported`. Every other decoder and encoder works.
- `withBlitz` in `ivcmd` is true when the build has blitz. A test that needs
  blitz checks that a build without it gives `decoder.ErrNotSupported`. It
  does not skip (D27).
- The Test workflow has a job `Test (no cgo)` on `ubuntu-26.04`, which
  builds, vets and tests with `CGO_ENABLED=0`. It runs the tests without
  the race detector, which needs cgo. The release still builds with cgo on,
  with blitz.
