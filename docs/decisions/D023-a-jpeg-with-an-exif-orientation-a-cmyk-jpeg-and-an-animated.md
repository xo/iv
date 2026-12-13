# D23. A JPEG with an EXIF orientation, a CMYK JPEG and an animated PNG keep no bytes

Status: Decided.

The Go decoders do not apply an EXIF orientation, and a terminal can, so a
JPEG whose orientation is not 1 shows a different image from the one that
iv sized. A terminal can convert the colors of a CMYK or YCCK JPEG
differently from the Go decoder, and some show them inverted. A terminal that
reads an animated PNG can play it, where iv shows its first frame. Each of
these is decoded and encoded again, as before D22. The reviews of D22 named
the three cases.

A maintainer decided on 2026-10-15, and asked for the orientation to be
applied. A JPEG whose orientation is not 1 is turned the right way up when it
is decoded (`ivimg.orient`), so it shows as the camera meant, and the turned
image is new pixels with no bytes.

ffmpeg wrote its snapshots and frames with the `apng` muxer, which writes an
animated PNG of one frame. They are now plain PNGs, written with the `png`
codec and the `image2pipe` muxer, so that they keep their bytes.
