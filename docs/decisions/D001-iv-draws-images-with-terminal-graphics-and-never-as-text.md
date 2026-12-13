# D1. iv draws images with terminal graphics and never as text

Status: Decided.

The first commit, `3b94bb5` (2024-02-02), draws with `github.com/kenshaw/rasterm`,
which writes Sixel, iTerm and Kitty graphics. `encoder/rasterm` does the same
today. If the terminal has none of the three, `iv` stops with the error that
`rasterm` returns.

A maintainer closed pull request 4, "Added ascii support and auto width", on
2025-08-23, with the comment that `iv` is an image viewer for terminals that
support terminal graphics, and that `iv` will not support terminals that do
not. Issue 3 says that Kitty detection belongs in `rasterm`, and that the
`TERM_GRAPHICS` environment variable selects a protocol.
