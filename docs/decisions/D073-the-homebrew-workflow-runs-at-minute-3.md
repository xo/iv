# D73. The Homebrew workflow runs at minute 3

Status: Decided. Amends D66.

D66 made `.github/workflows/homebrew.yml` run at 00:33 and 12:33 UTC. The
Homebrew workflow of usql runs at the same minute, and both push to the
`xo/homebrew-xo` tap. If both programs have a new release in the same 12
hours, the two runs can start together. Then the second push fails, because
the tap has a commit that the run does not have, and that formula waits 12
hours for the next run.

On 2026-12-19 a maintainer asked to move the workflow of iv to minute 3.

- `.github/workflows/homebrew.yml` runs every 12 hours, at 00:03 and 12:03
  UTC.
- On that day, the Homebrew workflows of the other programs of `xo` ran at
  the minutes 7, 9, 17, 33 and 39. Before you change the minute, read the
  schedules of the other programs, and choose a minute that no other
  workflow that pushes to the tap uses.
