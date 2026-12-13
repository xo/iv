# D11. Test data has one folder per decoder, and test.sh renders all of it

Status: Decided.

`7eb4ce8` (2026-09-11) reorganized `testdata/` into one folder per decoder and
added `testdata/README.md`. The files are inputs for `go test ./...` and
`./test.sh`, and none is a golden output. `5abc5a3` renamed `webp` to
`nativewebp` to keep the folder name equal to the decoder name.
`testdata/strings/` holds the command line arguments that are not files.

`test.sh` began in `b909ed8` (2026-08-04). It now renders every file and every
string in `testdata/` through a built `iv`.
