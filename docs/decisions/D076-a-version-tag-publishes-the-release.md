# D76. A version tag publishes the release

Status: Decided. Amends D53.

D53 made each run of the Release workflow draft a release. A maintainer then
wrote the notes and published the draft by hand. On 2026-12-25 the
maintainers decided, for every project, that a pushed version tag publishes
the release, so that no other computer needs a token that can publish.

- The message of the tag holds the notes of the release, so the tag must be an
  annotated tag. The workflow stops before the builds when the tag is not
  annotated, or when its message is empty.
- The job that publishes needs every build. It makes a draft, attaches the six
  archives, and then publishes it, so a published release always has its notes
  and its archives. When a job fails, start the failed jobs again.
- GitHub starts no workflow for a release that the token of a workflow
  published. So the Release workflow calls Announce Release itself. Announce
  Release also still runs when a maintainer publishes a release by hand.
- The tags v0.24.6 and v0.24.7 have no release. The build of v0.24.6 did not
  finish (D75), and v0.24.7 was only a draft. v0.24.8 holds their changes.
