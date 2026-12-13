# D50. ivy draws every pdf, and asks for a missing password

Status: Decided. Amends D49.

D49 kept the `vips-pdf` decoder after `ivy-pdf`. It drew a pdf that ivy
could not, and it asked for the password of an encrypted pdf at the
terminal. On 2026-11-18, a maintainer asked to remove it and to give its
work to ivy.

- `vips-pdf` is gone. The `vips` decoder takes only images, so libvips draws
  no pdf. If ivy cannot draw a pdf, `iv` shows the error of ivy.
- The ivy decoders give ivy the password of `--password`, and a function
  that asks for the password at the terminal while it is missing or wrong.
  The function asks at most three times, as `vips-pdf` did. If stdin is not
  a terminal, it does not ask, and the error says to give `--password`.
- Each format of ivy that takes a password asks for it in the same way, such
  as docx, pptx, odf and the Office 97 to 2003 formats, and not only a pdf.
- The plain and the encrypted pdf moved from `testdata/vips` to
  `testdata/ivy`. `TestPassword` in `decoder/ivy` gives the password with
  `--password`, with answers at the terminal, with too many wrong answers,
  and with no terminal.
