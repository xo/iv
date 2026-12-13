# D5. libvips decodes the formats that no Go package covers

Status: Decided. Amended by D8. Amended by D56.

`b7f68c3` (2024-02-08) added `github.com/xo/heif`, "not yet fully working", and
`34d692f` (2024-03-30) removed it. `ff44958` (2024-04-11) added libvips
through `github.com/davidbyttow/govips`. From then on, HEIC, HEIF, AVIF, JPEG
XL and the other formats that the Go decoders do not cover go to libvips.
Reason not recorded.
