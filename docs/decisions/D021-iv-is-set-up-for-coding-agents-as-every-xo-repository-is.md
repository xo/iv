# D21. iv is set up for coding agents as every xo repository is

Status: Decided. Amended by D70.

A maintainer decided on 2026-09-27 that every `xo` repository is set up for
coding agents the same way (dbmeta D110), and asked for the same setup here.
`iv` is a small library in this sense, so its decisions stay in this document
and are not split into one file each (dbmeta D111).

On 2026-10-15 a maintainer said that every `kenshaw` repository follows dbmeta
D110 too, and not only `iv`.

The setup is this:

- `AGENTS.md` holds the rules for a coding agent, and opens with the three
  standing rules. `CLAUDE.md` holds the one line `@AGENTS.md`, which Claude
  Code reads as an import.
- `CONTRIBUTING.md` has an Agent skills section with the two commands that
  install the skills.
- `simple-english` and `go-pedantry` are ordinary folders in
  `.agents/skills/<name>` and `.claude/skills/<name>`, and `skills-lock.json`
  names their source.
- `docs/` holds this document and [`BACKLOG.md`](../BACKLOG.md). Only
  `README.md`, `AGENTS.md`, `CLAUDE.md` and `CONTRIBUTING.md` are in the root.
- `.gitignore` ignores `.claude/settings.local.json`. It ignored all of
  `.claude/` before, so it now ignores everything in `.claude/` except
  `.claude/skills/`.
- `.gitattributes` starts with `* text=auto eol=lf`. The rule for `testdata/`
  in D13 comes after it, so it still wins for the test files.

`docs_test.go` holds the tests. `TestSkillsAreCopies` fails on a symbolic
link, on a missing copy, on two copies that differ, and on a skill that
`skills-lock.json` does not name. `TestClaudeImportsAgents` fails unless
`CLAUDE.md` is an ordinary file that holds only `@AGENTS.md`.
`TestTheRootHoldsFourDocuments` fails on any other `.md` file in the root.
`TestTheDecisionIndexIsComplete` compares the index above with the headings,
`TestAnAmendmentPointsBothWays` fails unless both decisions name each other,
and `TestEveryDecisionReferenceExists` fails on a bare reference to a decision
that this document does not hold.
