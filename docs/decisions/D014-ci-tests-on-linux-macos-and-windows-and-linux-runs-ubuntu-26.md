# D14. CI tests on Linux, macOS and Windows, and Linux runs ubuntu-26.04

Status: Decided. Amended by D68. Amended by D71. Amended by D74.

The test workflow runs on `ubuntu-26.04`, `ubuntu-26.04-arm`, `macos-latest`
and `windows-latest`. `8e060d0` (2026-06-23) first moved Linux to 26.04, and
`00872cc` (2026-09-12) moved it back after the rewrite, with the reason:
`vipsgen` generates its bindings against libvips 8.18, and Ubuntu 24.04 ships
8.15.

Windows builds under MSYS2 in the UCRT64 environment (`2aaf573`).
The reason was in the workflow and the README: the mupdf of go-fitz called
`__intrinsic_setjmpex`, and only the UCRT runtime has it. D28 removed mupdf.
