# D69. iv moves to the xo organization

Status: Decided. Amends D66.

On 2026-12-13, a maintainer said that the repository had moved from
`kenshaw` to the `xo` organization on GitHub. The maintainer asked to change
the module name, and to fix what the move breaks. GitHub sends the old URL,
`github.com/kenshaw/iv`, to the new one. The repository kept its releases,
its settings and its secrets.

- The module is `github.com/xo/iv`, and each import of a package of `iv`
  uses that path. `go install github.com/xo/iv@latest` installs `iv`. The
  releases up to v0.24.3 keep the old module path, so the next release is
  the first that the new path installs.
- The release, AUR and announce workflows read the name of the repository
  from `github.repository`, so they did not change.
- The Homebrew formula moves from the `kenshaw/homebrew-iv` tap to the
  `xo/homebrew-xo` tap, which holds the formulas of `xo` and `usql`.
  `brew install xo/xo/iv` installs it. `.github/workflows/homebrew.yml`
  bumps the formula there, with the same secret and the same account as the
  Homebrew workflow of usql. The maintainers will delete the
  `kenshaw/homebrew-iv` tap. This amends D66, which named that tap.
- The AUR packages `iv-cli` and `iv-cli-bin` keep their names. Their `url`,
  their sources and their nvchecker files name `xo/iv`. Their dependencies
  still named libvips, ImageMagick, libheif, libjxl, poppler and LibreOffice,
  which `iv` no longer uses (D49, D56). They now name the libraries that the
  binary links, which are fontconfig, glibc and libgcc. `ffmpeg` is an
  optional dependency, for the `ffmpeg` and `tag` decoders (D7). The
  aur-bump script of a maintainer reads the same nvchecker files.
- `github.com/kenshaw/rasterm` and `github.com/kenshaw/colors` do not move.
