# D66. A scheduled workflow keeps the Homebrew formula current

Status: Decided. Amends D52. Amended by D69. Amended by D73.

Announce Release bumped the formula in the `kenshaw/homebrew-iv` tap when a
release was published, as it did for the AUR packages before D52. Nothing
tried the bump again when it failed, or when the event did not arrive. On
2026-11-25, the AUR workflow pushed the v0.24.0 bump of `iv-cli-bin` with no
release notes, because the GitHub API gave a 403 to a request with no token.
Announce Release made the same request with no token, and did not stop on a
failure. On 2026-11-27, a maintainer asked to move the Homebrew bump to a
workflow that runs on a schedule, as the AUR bump does.

- `.github/workflows/homebrew.yml` runs every 12 hours, at 00:33 and 12:33
  UTC, and can also be started by hand. It does not run on the release
  event.
- It reads the tag of the latest published release with `gh`, and the
  version in the `url` of `Formula/iv.rb` in the tap. The formula is behind
  when that version is lower than the release. A formula that is at the
  release, or past it, is left alone.
- It bumps the formula only when it is behind. If a bump fails, the next run
  tries again.
- The Homebrew and AUR workflows send the token of the workflow when they
  read the release notes from the GitHub API. A bump stops, and pushes
  nothing, when the request fails or the release has no notes.
- Announce Release keeps only the Discord announcement.
