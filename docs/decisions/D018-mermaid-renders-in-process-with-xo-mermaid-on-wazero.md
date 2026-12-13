# D18. Mermaid renders in process with xo/mermaid on wazero

Status: Decided. Amends D7. Amended by D36.

`dbb6c69` (2025-08-28) rendered mermaid with the `mmdc` command, and `cab5f7e`
added its default icon pack and a white background. `2a02ec6` (2026-09-13)
replaced `mmdc` with `github.com/xo/mermaid`, which runs on
`github.com/tetratelabs/wazero`. It replaced `--mermaid-icons` with
`--mermaid-theme`, and it keeps the compiled code in the user cache folder,
under `iv/wazero`. The README gives the reason: the renderer needs no browser
and no Node. It also gives the cost: the renderer is a reimplementation, so
the output is like mermaid and not the same, and icon packs do not work.
