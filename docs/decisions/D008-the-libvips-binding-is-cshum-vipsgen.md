# D8. The libvips binding is cshum/vipsgen

Status: Decided. Amends D5. Amended by D56.

`ad71d8f` (2026-02-01), "Change vips package", replaced `davidbyttow/govips`
with `github.com/cshum/vipsgen`. The commit gives no reason. The README gives
one result: `vipsgen` generates its bindings against libvips 8.18, so `iv`
needs libvips 8.18 or later. `1b24400` (2026-06-23) later set the `Unlimited`
and `Memory` load options of `vipsgen`. A maintainer wrote on issue 5 that the
new `vipsgen` can override the memory security limits of libvips.

A maintainer asked on 2026-11-09 to move to `github.com/cshum/vipsgen/v2`. In
v2, an option is a pointer when libvips takes a zero that differs from its
default, and a nil pointer means that the option is not set. v1 dropped an
option of zero. The nearest kernel is 0, so `Image.Resize` in `vips/` scaled
small images with lanczos3 where `ivimg.Nearest` asked for nearest neighbor.
`TestResizeNearest` fails when that happens again.
