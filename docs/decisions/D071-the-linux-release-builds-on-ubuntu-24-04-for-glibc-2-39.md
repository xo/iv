# D71. The Linux release builds on Ubuntu 24.04, for glibc 2.39

Status: Decided. Amends D14.

A Linux binary needs the glibc that it was linked against, or a later one.
The Release workflow built v0.24.4 on Ubuntu 26.04, and that binary needs
glibc 2.43, for `acosf`, `asinf` and `atan2f`. It does not start on Ubuntu
24.04, on Debian 13, or on a Fedora before 44.

On 2026-12-19, a maintainer asked for apt and rpm packages of `iv`, in the
repositories at `apt.xoxo.sh` and `rpm.xoxo.sh` that every `xo` command
shares. A package of a binary that needs glibc 2.43 installs on very few
systems, so the maintainer chose to build the Linux binaries on an older
base.

The archives of blitz set the lowest base. `libblitz1.a` of blitz v0.1.9
calls `__isoc23_sscanf` and `__isoc23_strtol`, which glibc 2.38 added, so
`iv` does not link with an older glibc. Its calls of `pidfd_getpid` and
`pidfd_spawnp` are weak, so they do not set the base. Ubuntu 24.04 has glibc
2.39, and no runner of GitHub has 2.38.

- The Release workflow builds the Linux binaries on `ubuntu-24.04` and
  `ubuntu-24.04-arm`. They need glibc 2.39, so they start on Ubuntu 24.04
  and later, Debian 13 and later, and Fedora 40 and later. They do not start
  on Debian 12 or on RHEL 9.
- After each Linux build, the step "Check the glibc version" reads the
  highest glibc version that the binary needs, and stops the release when it
  is newer than `GLIBC_FLOOR`, which is 2.39. A dependency that raises it
  then stops a release, instead of making a binary that does not start.
- The Linux jobs of the Test workflow that build with cgo run on
  `ubuntu-24.04` and `ubuntu-24.04-arm`, the base of the release. The jobs
  `Test (no cgo)` and `Lint` stay on `ubuntu-26.04`, so CI builds on both.

A base older than glibc 2.38 needs blitz to build its archives without the
C23 functions of glibc. That, and the packages themselves, are in
[`BACKLOG.md`](../BACKLOG.md). The packages wait for one design of the
shared repositories, which the maintainers agree on with zuzu (zuzu D65).
