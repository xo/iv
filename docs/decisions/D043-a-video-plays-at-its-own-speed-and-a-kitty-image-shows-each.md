# D43. A video plays at its own speed, and a Kitty image shows each frame

Status: Decided. Amends D19. Amends D22. Amends D42.

On 2026-11-14, a maintainer found that a long video played too fast. That was
the sampling of D19: a video longer than a minute was cut into 720 frames,
spread over its length, and played in one minute. A 3 minute test video played
one frame for each 250 ms of video, in 59.9 s, in v0.21.1 and with D42 alike. A
maintainer asked that a video play at its own speed and length, and said that
dropped frames are fine.

The `ffmpeg` decoder now decodes a video once, from the start. It uses the
frame rate that ffprobe reports, up to 30 frames a second, or `--fps`.
ffmpeg scales each frame to the size that it is shown at, and writes it as
raw RGBA pixels. A raw frame needs no encode in ffmpeg and no decode in
`iv`, and Kitty sends it as it is. ffmpeg turns a rotated video upright, so
`iv` reads the rotation from ffprobe and swaps the width and the height for
90 and 270 degrees. The seek mode of D19 for long videos is gone.

`decoder.Anim` has a `Video` field. For a video, the player of D19 has two
changes. A pass is as long as the video, with no limit of one minute. The
player drops each late frame, also one that the decoder made late, so that
the video keeps its length. For any animation, the clock now starts at the
first frame, so the time that ffmpeg takes to start makes no frame late.

A maintainer also found that `rocket.json` plays too fast in Ghostty 1.4.0 when
the terminal plays it (D42), and asked that the stream be the default. So
`--animate-mode auto` now uses the `KittyStream` of rasterm v0.3.0 on a
terminal that plays Kitty animations, and one image for each frame on any other
terminal. The terminal never stores more than two frames, so the size limit of
D42 is gone. `--animate-mode kitty` still sends one animation that the terminal
plays. The cause in Ghostty is not known, and rasterm keeps it in its backlog.

In kitty 0.50.0, `sample_960x540.mp4`, which is 13.3 s at 29.97 frames a
second, played its 400 frames in 13.36 s with none dropped, at 960x540 and
at 2000x1125. A test video with a rotation of 90 degrees played upright at
360x640, 49 frames in 2.0 s. `testdata/ffmpeg` holds two videos for these
tests, `testsrc2.mp4` and `testsrc2-rotated.mp4`.
