# D52. A scheduled workflow keeps the AUR packages current

Status: Decided. Amended by D66.

The Announce Release workflow bumped the AUR packages `iv-cli` and
`iv-cli-bin` when a release was published. Nothing tried a bump again when
it failed, or when the event did not arrive. On 2026-11-15, the bump of
`iv-cli-bin` for v0.23.0 failed, because GitHub gave a 404 for an asset of
the release that it had just published. On 2026-11-19, a maintainer asked to
move the bump to a workflow that runs on a schedule.

- `.github/workflows/aur.yml` runs every 12 hours, at 00:23 and 12:23 UTC,
  and can also be started by hand. It does not run on the release event.
- Its first job reads the tag of the latest published release with `gh`,
  and the version of each package from the RPC interface of the AUR. A
  package is behind when its `pkgver` is lower than the release. A package
  that is at the release, or past it, is left alone.
- A second job bumps only the packages that are behind, in an Arch Linux
  container, as Announce Release did. It does not start when no package is
  behind. If a bump fails, the next run tries again.
- Announce Release keeps the Homebrew formula and the Discord announcement.
  D66 moves the Homebrew formula to a scheduled workflow.
- GitHub turns off a scheduled workflow in a public repository after 60 days
  with no activity. A maintainer then turns it on again on the Actions tab.
