# D15. A release builds for Linux, macOS and Windows

Status: Decided. Amended by D75.

`5bdd98e` (2025-01-02) cut the release to Linux amd64 and turned off macOS,
Windows and ARM, with no reason. `3890a24` put back the ARM cross builds,
`2aaf573` (2026-09-12) builds arm64 on a native runner, and `13ec599` removed
the 32-bit ARM build, with no reason. `6c72a47` (2026-09-12), "Add macos +
windows release builds", builds macOS on a native runner for each
architecture and joins the two into a universal binary with `lipo`. The
comment gives the reason: a cross build needs a libvips for the other
architecture, and Homebrew does not install one. Windows builds under MSYS2,
as D14 says.
