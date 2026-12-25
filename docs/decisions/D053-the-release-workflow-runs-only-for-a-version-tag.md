# D53. The Release workflow runs only for a version tag

Status: Decided. Amended by D76.

The Release workflow ran on each push. It built the binaries for Linux,
macOS and Windows on seven runners, and drafted a release only when the push
was a tag. On 2026-11-19, a maintainer asked that a push only be tested, to
stay inside the limits of GitHub Actions.

- The Release workflow runs only for a pushed tag that starts with `v`. Each
  of its runs drafts a release.
- The Test workflow runs on each push and each pull request, as D14 says. It
  builds no binaries for a release. Its `go build ./...` step makes sure
  that the code compiles.
- A change to `build.sh` or to the Release workflow is tested only by the
  next tag. The job that drafts the release needs every build, so a draft
  is made only when every build passed.
