# D40. zuzu draws an emoji in color

Status: Decided.

Without a font for emoji, zuzu draws nothing for an emoji, and reports the
character with `zuzu.ErrNoGlyph`. zuzu v0.6.0 added the package
`github.com/xo/zuzu/text/emoji`, which holds the font Noto Color Emoji. A
render that gets the font through `zuzu.WithEmoji` draws an emoji in color.

On 2026-11-12, a maintainer decided that `iv` passes the font. The binary grew
by 10.7 MB, from 138.0 MB to 148.7 MB. `testdata/zuzu/emoji.mmd` is a flowchart
with an emoji in each label, and `TestDecodeEmoji` fails when zuzu reports an
emoji that no font has.
