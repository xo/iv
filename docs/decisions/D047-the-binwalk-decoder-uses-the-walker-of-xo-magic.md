# D47. The binwalk decoder uses the walker of xo/magic

Status: Decided. Amends D7. Amends D27.

The `binwalk` decoder ran the `binwalk` command with `--extract` into a
temporary folder, and kept the extracted files that a builtin decoder reads
(D7). Linux CI built binwalk 3 with `cargo`, because binwalk 2 of Ubuntu
could not extract the image in `testdata/binwalk/icon.afdesign`, and Windows
had no package of it.

On 2026-11-15, a maintainer asked to move to the walker of xo/magic, a port
of binwalk 3 to Go. `iv` first required its untagged commit `665c775`, then
magic v0.6.0, the first release with the walker, and then v0.6.1. The decoder now walks
the file in memory with `walk.WalkBytes`, and needs no command and no
temporary folder:

- It keeps a match of png, jpeg, gif or bmp, and a RIFF that holds a WebP,
  when a builtin decoder reads its extension. A WAVE is a RIFF too, so the
  description decides.
- It walks to depth 1, so it also finds an image in a file of an archive
  that it finds, as `--extract` does. It does not walk into an image match,
  because the walker carves an image as a file of its own, and would find
  it again. It unpacks at most 256 MiB from one match.
- Each image is named by its offset in hex, with 8 digits, and by the name
  of the file that holds it, so the names sort in the order of the file. The
  name of a member comes from the file, so it is cleaned into a path that
  stays in the file set.
- It imports `walk/format/all`, and the stream decoders of
  `compress/xz` and `compress/zstd`, which are modules of their own. The
  walker unpacks xz, lzma and zstd only with them, as the binwalk command
  does.

`icon.afdesign` gives the same png, at offset 0x1D279, and the same output,
byte for byte. The walker and its stream decoders add 1.03 MB to the release
build, from 106.64 MB to 107.67 MB. CI no longer installs binwalk.

magic v0.6.0 missed an xz stream when the bytes before it were at least the
bytes from its start to the end of the input, where binwalk 3.1.0 finds it.
The walker had copied a fault of binwalk after 3.1.0, which is reported as
ReFirmLabs/binwalk#982. magic v0.6.1 fixed it, and `TestDecodeXZ` puts its
stream after 256 bytes.
