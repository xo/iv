# D42. A Kitty terminal that can play an animation plays it itself

Status: Decided. Amends D19. Amends D22. Amended by D43.

rasterm v0.2.0 changed its API (rasterm D26, rasterm D27), and added Kitty
animation (rasterm D25, rasterm D28). On 2026-11-14, a maintainer asked to move
`iv` to it, and to change the encoding and the animation to match.

`iv` calls `rasterm.Detect` once, before the first image, when it draws to the
terminal. Detect asks the terminal which protocols it supports, so the
protocol is right over SSH too. `ivctx.Config.Terminal` keeps the answer, and
the terminal encoder reads it from there. These rules apply:

- `iv` reads no input, so it drops the keys that the user types while Detect
  waits for the answers.
- When `TERM_GRAPHICS=halfblock` selects half blocks, `iv` stops with
  `rasterm.ErrTermGraphicsNotAvailable`. Half blocks draw an image as text,
  and `iv` does not do that (D1).
- When the ioctl of the terminal gives no size in pixels, the size of a cell
  that the terminal reports to Detect sets the display size.

On a terminal that plays a Kitty animation, `--animate` sends the frames as
one animation. `iv` sends each frame once, as the decoder makes it, and the
terminal keeps the time. No frame is dropped, and `--loop` sends nothing
after the first pass. kitty 0.50.0 and later report that they play
animations. Older kitty and Ghostty 1.4.0 and later play them and do not
report it, so `iv` also takes the name kitty, and the name ghostty with
version 1.4 or later. Another terminal with the Kitty protocol, such as
WezTerm or Konsole, shows only the first frame. There, and for Sixel and
iTerm, `iv` draws one image for each frame, as D19 describes.

The terminal stores every frame of an animation. Ghostty keeps 320 MB of images
for a screen by default, and kitty 320 MiB. The other images on the screen
count too, and a frame that does not fit fails with no message, because rasterm
sends `q=2`. When the frames need more than 256 MiB, at 4 bytes for each pixel
of the first frame, `iv` draws one image for each frame. The first limit was
320 MiB, which is 335.5 MB. In Ghostty, the last frames of
`testdata/ffmpeg/sample_960x540.mp4`, 331.8 MB in all, did not play. rasterm
D25 says that video must stay one image for each frame, because a stream has no
end. A video in `iv` is sampled to at most 720 frames (D19), so it has an end,
and the same limit applies to it.

A pass ends as it did before: at the start of the last frame, or after one
minute. With `--loop`, the terminal plays the frames until the playback is
interrupted. An interrupt stops the animation on the frame that shows.

In kitty 0.50.0, with a display of 2619x1220, `iv` sent the 6 frames of
`animated.gif` in 0.8 ms. It sent the 65 frames of `fire.lottie` at 1024x1024
in 2.2 s, as fast as okage drew them (D41). The first pass plays at that
speed. Each pass after it plays at the speed of the animation, 1.08 s, where
the player of D19 drew each pass in about 2.3 s. Ghostty and tmux were not
tested.

`iv` draws one image for each frame on the other terminals. On Kitty, it
deletes the images of the terminal before each frame. In tmux, the delete now
goes through the passthrough of tmux, which dropped it before.

On 2026-11-14, a maintainer found that `rocket.json` plays differently in
Ghostty 1.4.0. Its 40 frames draw the cycle of the rocket twice, and one image
for each frame showed both cycles. As one Kitty animation in Ghostty, it showed
one. The frames are the same in both cases, because okage draws frames 0 to 39
for each. The cause in Ghostty is not known. A maintainer asked for
`--animate-mode` to compare the two in one build: `auto` chooses as above,
`kitty` always sends one Kitty animation with no check of the name or of the
size, and `frames` always draws one image for each frame.

A maintainer then asked that `iv` use one Kitty image for any animation, and
make a frame only when the player needs it. The protocol does not report which
frame the terminal shows, so an animation that the terminal plays must store
every frame. rasterm v0.3.0 added `KittyStream` for this (rasterm D29). The
image stays stopped, and it holds two frames. For each frame, rasterm writes
the picture into the frame that is not shown, and then shows it. The player of
D19 keeps the time, and drops a late frame as before. So `--animate-mode` has
four values:

- `auto` sends one Kitty animation to a terminal that plays it, when the
  frames fit, and uses the stream when they do not. Any other terminal gets
  one image for each frame.
- `kitty` always sends one Kitty animation, with no check of the size.
- `stream` always uses the stream.
- `frames` always draws one image for each frame.

In kitty 0.50.0, the stream drew the 40 frames of `rocket.json` in 0.65 s.
With `auto`, `fire.lottie` at 2619x1220 used the stream and drew all 65
frames, and `sample_960x540.mp4` at 2000x1125 drew 156 of 160 frames. The
stream was not tested in Ghostty.
