# D30. A PNG or a JPEG decodes its pixels only when they are needed

Status: Decided.

A maintainer decided on 2026-10-15. `ivimg.DecodePNG` and `ivimg.DecodeJPEG`
read the size and the color model from the header, and decode the pixels when a
step or an encoder asks for them. A terminal that gets the bytes of the file
never decodes them: the render of `png/precision.png` for Kitty went from 20.8
ms to 2.2 ms. A file with a good header and bad data now fails when the pixels
are asked for. The image keeps the error, and the scaler, the compositor and
the encoder entries return it.
