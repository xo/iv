# D54. A script makes the screenshots of the README in Ghostty

Status: Decided.

On 2026-11-19, a maintainer asked for screenshots in `README.md` of what the
output of `iv` looks like in Ghostty, made by a script.

- `docs/screenshots/screenshots.sh` builds `iv`, and makes eight screenshots
  of files in `testdata/`: a png, an svg, a Mermaid flowchart, a Vega-Lite
  chart, a Markdown document, a Word document, a font and a WIFI code.
- It runs on Sway. For each screenshot, it opens a Ghostty window of
  1400x880 pixels with the default configuration of Ghostty, on a workspace
  of its own, so that no other window covers it. It runs `iv` in the window,
  captures the window with `grim`, and compresses the PNG with `optipng`.
- Each window ends its command, and so closes with no confirmation, when
  its screenshot is taken, or when the script ends early.
- The window shows the command line of `iv`. The script gives `iv` a width
  of one column less and a height of four rows less than the terminal, so
  that the command line stays on screen, and the command line does not show
  those options.
- A screen lock makes each screenshot black, so the script must run while
  the screen is not locked.
