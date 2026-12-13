# D65. zuzu takes the emoji font and the time when it parses

Status: Decided.

zuzu v0.10.0 accepts `zuzu.WithEmoji` in `zuzu.Parse`, because a sequence
diagram, a pie and a mindmap lay out their labels when they compile, and
adds `zuzu.WithNow` (zuzu D38). A maintainer asked on 2026-11-26 to take
zuzu v0.10.0.

- The `zuzu` decoder gives the emoji font to the parse, and no longer to the
  render. The render uses the font of the chart. Before, a sequence diagram
  measured an emoji with no font. `testdata/zuzu/emoji-sequence.mmd` drew
  360 pixels wide then, and draws 420 pixels wide now, with more room
  between its participants.
- The decoder gives the parse the time of the run with `zuzu.WithNow`, so
  that a gantt draws the marker of today, as Mermaid does. A gantt whose
  dates do not hold today draws no marker. The same file can therefore draw
  differently on another day, and no test compares the pixels of a gantt.
