# D33. Kitty gets raw pixels compressed with zlib when they compress well

Status: Decided. Amends D22.

A maintainer chose the design on 2026-10-15, from measurements of each file
that Kitty gets as raw pixels in iv, and the rasterm session built it as
rasterm D18 and D19. iv requires rasterm v0.1.20. For raw pixels of over 64
KiB, the Kitty encoder writes one zlib stream at level 1, and checks after each
64 KiB that the output so far is under 25% of the input so far. At the first
check that fails, it sends the pixels raw. A PNG is still sent as its bytes.

The first form checked only the first 64 KiB, which is the top rows of an
image. A photo with a flat top then compressed whole, at 11 ms where raw took
1.35 ms. A maintainer chose on 2026-10-15 to check after each 64 KiB. In iv, a
page of markdown now goes to Kitty as 186 KB in place of 8 MB of raw RGBA, and
a photo stays raw.

rasterm v0.1.19 flushed the zlib stream at each check, and Ghostty 1.3.1 then
closed itself on `gxps/example.xps` at 1390x1966, over ssh. Each flush wrote a
stored block of 1 byte and an empty one after each block of 65535 bytes.
Python's zlib and Zig 0.16 inflate that stream, so the fault is in the inflater
of that Ghostty, likely an older Zig. The same pixels in one stream with no
flush, raw, and as a PNG all worked. rasterm v0.1.20 checks without a flush, so
the stream is one plain stream of all the pixels, and a maintainer confirmed
that it works in Ghostty.
