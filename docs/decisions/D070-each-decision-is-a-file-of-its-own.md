# D70. Each decision is a file of its own

Status: Decided. Amends D21.

On 2026-12-13, after the move of D69, a maintainer asked for the documents
of `iv` to have the same structure as the documents of the other `xo`
repositories. The maintainer asked to use those repositories as models, and
not to copy their text.

D21 kept the decisions in `docs/PLAN.md`, because dbmeta D111 lets a small
library keep them there. Most `xo` repositories now keep one file for each
decision, as magic, ivy, okage, zuzu, transit, hail, usql and dbmeta do.
`docs/PLAN.md` held 68 decisions in 1,806 lines. magic and zuzu moved theirs
at about the same count.

## The layout

- Each decision is `docs/decisions/D<nnn>-<title>.md`, with the number in
  three digits, so that a listing sorts in order. The file opens with
  `# D<n>. <title>`, a blank line, and `Status: <status>.`.
- `docs/decisions/README.md` is the index. GitHub shows it as the page of
  the folder.
- `docs/PLAN.md` keeps the purpose, the current state, the direction and the
  open questions.
- A reference by number, such as D22, does not change, because it names a
  number and not a place in a file.

## How the decisions moved

A script cut `docs/PLAN.md` at each decision heading, and wrote each decision
to its file. The text of the decisions did not change. The two links to
`BACKLOG.md` now go one folder up. The decisions held 16,144 words in the old
file, and the new files hold 16,212. Each of the 68 files has one more word,
"Status:".

## The tests

`docs_test.go` reads the folder. `TestTheDecisionIndexIsComplete` compares
each row of the index with the name of the file, and with the title and the
status in it. `TestAnAmendmentPointsBothWays` compares the status lines.
`TestEveryDecisionReferenceExists` fails on a bare reference to a number that
has no file.

## The other documents

- `AGENTS.md` has a section on the numbers of decisions and questions, and a
  section on the Claude Code sessions of the other `xo` repositories.
- `README.md` has a Related projects section and a License section.
- `CONTRIBUTING.md` has a Releases section.
