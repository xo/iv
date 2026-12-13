# D32. iv is built for 64-bit targets only, and has no static build

Status: Decided.

A maintainer decided on 2026-10-15. `13ec599` had removed the 32-bit ARM
release, and the README still described 32-bit targets. The README section and
the 32-bit ARM path of `build.sh` are removed, and the stub of go-fitz went
with D28. The static Linux build was commented out of the release, and `-s` of
`build.sh` is removed.
