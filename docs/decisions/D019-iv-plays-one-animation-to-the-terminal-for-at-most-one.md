# D19. iv plays one animation to the terminal, for at most one minute

Status: Decided. Amended by D42. Amended by D43.

`e3d2ea5` (2026-09-18) added `--animate` for a gif, a lottie file and a video,
and `d2151b1` changed how the frame rate is chosen. The README gives the
rules:

- `--animate` takes exactly one file, and it does not work with `--out`.
- One pass plays for at most one minute.
- A video is sampled at 12 frames per second across its length.
- Playback follows the clock and drops a frame that is late, unless the
  decoder made it late (see below).
- `--loop` and `--fps` imply `--animate`.

An animated WebP or APNG does not play. No text gives a reason, and
[`BACKLOG.md`](../BACKLOG.md) holds the item.

On 2026-11-13, a maintainer found that `--animate` showed only the first frame
of a lottie. A frame of okage v0.6.0 took longer to draw than its time on
screen, so every frame after the first came late, and the player dropped each
one. A dropped frame saves time only when the drawing is slow and the next
frame is ready. The decoder makes each frame in turn, so a frame that the
decoder made late is followed by another late frame. The player now measures
how long it waited for each frame. When it waited 1 ms or more, it draws the
late frame and moves the rest of the pass back by the time lost. `fire.lottie`
at 1024x1024 showed 1 of its 65 frames, and now shows all 65 in 2.3 s, where
the animation is 1.08 s long. `TestPlaySlowProducer` covers it.
