# Contributing to iv

Read these documents before you change anything.

[`AGENTS.md`](AGENTS.md) holds the rules: the standing rules, the layout, the
Go conventions and the commands to run. It is written for an AI coding agent,
and everything in it applies to a person too. `CLAUDE.md` holds one line that
imports it, for Claude Code.

[`docs/PLAN.md`](docs/PLAN.md) holds the plan. The open questions for the
maintainers are at the end of it.

[`docs/decisions/`](docs/decisions/README.md) holds every decision that this
project made, one file each. Its index lists each decision with its status.
Read the status, because some decisions amend an earlier one.

[`docs/BACKLOG.md`](docs/BACKLOG.md) holds the work that is known and not
done.

Do not decide an open question on your own. Ask a maintainer.

## Build dependencies

`iv` is cgo code, because the `blitz` decoder is. A build with cgo off needs
only Go, and has no `blitz` decoder. The [Building](README.md#building)
section of `README.md` names the libraries for each platform, and the
commands for a build with no `blitz`.

## Before you send a change

Run these commands in the repository root. All of them must pass, and
`gofmt -l .` must print nothing:

```sh
gofmt -l .
go build ./...
go vet ./...
go test -race -timeout 30m ./...
golangci-lint run ./...
```

CI runs the same tests on Linux and Windows for each push. The macOS workflow
runs them on macOS, and a maintainer starts it by hand (D74). The tests fail
when a decoder command is missing, so install `ffmpeg` first. The Optional
tools section of [`README.md`](README.md#optional-tools) says what it is for.

After you push, make sure that every job of the Test workflow on GitHub
passes. A test can pass on your computer and fail on a slower runner, or on
Windows, where a command ends each line of its output with `\r\n`.

If you changed a decoder, an encoder or the pipeline, also run the smoke test.
It renders every file in `testdata/` through the command:

```sh
go build -o ./iv . && ./test.sh
```

If you changed how an image is decoded, scaled or encoded, run the benchmarks
and compare them with the last release. The Performance section of
[`README.md`](README.md#performance) holds the commands and the last results.

## Screenshots

`docs/screenshots/screenshots.sh` makes the screenshots in `README.md`. It
needs Sway, Ghostty, grim, jq and python3. It opens a Ghostty window for each
screenshot, on a workspace of its own, so do not use the computer while it
runs. If a change alters how `iv` looks in a terminal, run it, and look at
each screenshot before you send the change.

## Agent skills

The repository carries two agent skills. A skill is a set of instructions
that a coding agent loads for a task. `simple-english` sets how prose is
written, and `go-pedantry` sets how Go is written.

`skills-lock.json` names the source of each skill. The `skills` command from
npm writes that file, and version 1.7.0 is the one measured. It writes each
skill into two folders. Codex and the other agents read
`.agents/skills/<name>`, and Claude Code reads `.claude/skills/<name>`.

To install or update a skill, run its command in the repository root:

```sh
npx skills@1.7.0 add AminBlg/SimpleEnglish --skill simple-english --agent codex claude-code --copy -y
npx skills@1.7.0 add oborchers/fractional-cto --skill go-pedantry --agent codex claude-code --copy -y
```

Keep `--copy`. Without it, the command writes `.claude/skills/<name>` as a
symbolic link. A Windows checkout writes a symbolic link as a text file, and
Claude Code then loads no skill and reports nothing. `TestSkillsAreCopies`
fails on a link, and it fails when the two folders differ. See D21.

`.claude/settings.local.json` holds the Claude Code permissions of one
person. The root `.gitignore` ignores it, and it ignores everything else in
`.claude/` except the skills.

## Releases

The maintainers make each release. A release has a version tag, such as
`v0.24.3`, and the Release workflow runs only for a version tag (D53).

1. Make sure that every job of the Test workflow passed on the commit to
   release. Then start the macOS workflow from the Actions page of the
   repository, and make sure that it passed too (D74). It tests
   macOS on Intel. Nothing tests Apple silicon (D77).
2. Write the notes of the release to a file, such as `notes.md`. Tag the
   commit with the notes as the message of the tag, and push the tag. Without
   `--cleanup=whitespace`, git removes each line that starts with `#`:

   ```sh
   git tag -a --cleanup=whitespace -F notes.md v0.24.8
   git push origin v0.24.8
   ```

3. The Release workflow builds `iv` for Linux amd64 and arm64, for macOS
   amd64 and arm64 and as one universal binary, and for Windows amd64
   (D15, D32, D75). When every build passes, it publishes the release with
   the notes and the six archives (D76). If a job fails, start the failed
   jobs again from the Actions page.
4. The Release workflow then posts the release to Discord. Scheduled
   workflows update the AUR packages `iv-cli` and `iv-cli-bin`, and the
   formula in the `xo/homebrew-xo` tap, within 12 hours (D52, D66, D69).
   They put the notes of the release in their commits.
5. The APT and RPM workflows put the packages of the release in the
   repositories at `apt.xoxo.sh` and `rpm.xoxo.sh` within 12 hours (D72).
   To publish sooner, start a workflow by hand:

   ```sh
   gh workflow run apt.yml
   gh workflow run rpm.yml
   ```
