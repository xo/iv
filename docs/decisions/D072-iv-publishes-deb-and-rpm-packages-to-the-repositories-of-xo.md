# D72. iv publishes deb and rpm packages to the repositories of xo

Status: Decided.

On 2026-12-19, a maintainer asked for apt and rpm packages of `iv`, in the
repositories that the `xo` programs share: `https://apt.xoxo.sh` and
`https://rpm.xoxo.sh/`. Each repository is a Cloudflare R2 bucket. zuzu
published there first (zuzu D65), with workflows that it copied from usql.
Those workflows assumed one program for each bucket, and deleted the
packages of the other programs. The maintainers approved one design for the
shared buckets, and zuzu has it on its main branch at `38d1684`:

- In the apt bucket, a program writes and deletes only its own folder
  `pool/main/X/PROGRAM`. A run downloads the rest of the pool, and writes the
  index of the whole pool. Its Release file has the origin and the label
  `xo`.
- In the rpm bucket, a program writes and deletes only the files that match
  `PROGRAM-[0-9]*.rpm`, and never deletes a file of the index.

`iv` copies the two workflows of zuzu, as `.github/workflows/apt.yml` and
`.github/workflows/rpm.yml`, with the nFPM configurations in `.github/apt/`
and `.github/rpm/`. They read the secrets of the buckets and the signing key,
which xo/iv has. Like the AUR and Homebrew workflows (D52, D66), they run
every 12 hours, and change nothing when the repository is current. They run
at the minutes 41 and 51, which no other `xo` program uses. Two programs that
publish at the same minute race on the shared index.

The packages of `iv` differ from those of zuzu:

- The binary of `iv` links fontconfig, libgcc and glibc (D56). The deb
  depends on `libc6`, `libfontconfig1` and `libgcc-s1`, and the rpm on
  `glibc`, `fontconfig` and `libgcc`. Both suggest `ffmpeg`.
- Each package depends on the glibc version that its binary needs, which
  the workflow reads with `readelf`. A configuration holds `@GLIBC@`, and the
  workflow writes the version in its place. The repositories keep the
  packages of three releases. The binaries of v0.24.5 and later need glibc
  2.39 (D71), and those of v0.24.4 and earlier need 2.43.
- The archives of `iv` hold the binary and `LICENSE`, and no folder
  `licenses`, so the packages hold only those.

The README tells a user of apt to save the key as `xo.gpg` and the source as
`xo.list`, because every `xo` program is in one apt repository. Two files of
`/etc/apt/sources.list.d` that list the same repository with two keyrings
make apt stop with an error.
