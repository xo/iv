# D34. A test file that crashes a command on one system is not decoded there

Status: Decided. Amends D27. Amended by D49.

On macOS, `ebook-convert` of calibre 9.16 sometimes crashes with a
segmentation fault when it converts `calibre/sample.fb2`. It crashed in 2 of
about 5 CI runs, on 476d042 and on the tag v0.19.3, and passed when the job
ran again. It never crashed on Linux. The epub, mobi and azw3 files convert on
macOS every time.

A maintainer decided on 2026-10-28 that CI does not decode that file on macOS.
`untestedFiles` in `ivcmd/decode_test.go` names each such file with its
reason. The test still checks the mime type and the decoder of the file, and
skips only the decode.

A test can now skip for three reasons, and a map in `ivcmd/decode_test.go`
names each case for each system:

- `untested` names a command that CI does not install (D27).
- `unsupported` names a libvips operation that the libvips of CI is built
  without. On Windows, that is `gifsave_buffer`, because the libvips of MSYS2
  has no cgif.
- `untestedFiles` names a test file that crashes a command.
