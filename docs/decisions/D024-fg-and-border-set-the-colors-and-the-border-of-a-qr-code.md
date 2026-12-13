# D24. --fg and --border set the colors and the border of a QR code

Status: Decided.

`--fg` and `--border` set the colors and the quiet zone of a QR code until
`3a1e7b4` (2026-09-13), which changed the `qr` decoder to draw black on white
with the quiet zone of `go-qrcode`, and gave no reason. From then on nothing
read the two settings. The first form of this decision removed the flags, and
a maintainer asked on 2026-10-15 for them to be restored for QR codes.

`--fg` is the color of the modules, and black by default. `--bg` is the
background, and a transparent background, the default, draws white, because a
code with no background is hard to read on a dark terminal. `--border` is the
quiet zone in pixels, 40 by default, which is the 4 modules that the standard
asks for at 10 pixels a module. The defaults draw the same code as v0.18.1,
byte for byte. `TestDecodeColors` covers them.
