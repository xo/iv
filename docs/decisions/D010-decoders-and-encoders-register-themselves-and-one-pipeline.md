# D10. Decoders and encoders register themselves, and one pipeline runs them

Status: Decided.

`3890a24` (2026-09-11), "Massive rewrite", split `main.go` into these parts:

- `decoder` and `encoder` hold a registry each. A package registers an
  `Entry` with `Register` and a list of options.
- One package per format registers itself from `init`. `decoder/all` and
  `encoder/all` import every one of them, and `ivcmd` imports the two.
- `decoder` holds the pipeline. A decoder returns an image, a set of images,
  or a new input for the pipeline. The pipeline stops after 8 hand-offs, to
  bound a cycle between decoders (`maxDepth`).
- `ivctx` holds the configuration, which travels on the context.
- `ivcmd` holds the command, and `main.go` only runs it.

`5abc5a3` added `RegisterBuiltin` on the same day. It marks a format that is in
the `image.Decode` registry of Go, so that a container such as a comic archive
can render it. `bc0c9bf` (2026-09-12) reworked the pipeline for scaling, which
closed issue 2, "Add resize feature". A maintainer wrote on issue 2 that a
Claude agent did this work.
