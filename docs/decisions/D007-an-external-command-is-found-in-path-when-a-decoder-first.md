# D7. An external command is found in $PATH when a decoder first uses it

Status: Decided. Amended by D18. Amended by D47.

`4298105` (2025-01-30) runs `soffice` for office documents. `930d808`
(2025-01-30), "Switching to ffmpeg command for videos", replaced the
`go-astiav` library with the `ffmpeg` command. `dbb6c69` (2025-08-28) ran
`mmdc` for mermaid. Each looked up its command once, on first use.

`3890a24` (2026-09-11) moved the lookup to `internal/cmd` and added `binwalk`
as the decoder of last resort. The README gives the rule for a missing
command: the file fails to render with `<command> not in path`, and is not
skipped without a message. The audio card is the exception. Without
`ffmpeg`, it is drawn with no waveform.
