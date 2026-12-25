# Decisions

This folder holds every decision that shapes `iv`, one file for each, named
by its number and its title (D70). The table below is the index. Find a
decision by its number here, and then open its file.

Each file opens with its status:

- `Decided` means that the history shows that a maintainer chose it.
- `Proposed` means that the code follows it and nothing shows that a
  maintainer chose it. Ask a maintainer before you rely on it.
- `Amends Dn` names an earlier decision that this one changes, and
  `Amended by Dn` names a later decision that changes this one. Read the
  later decision too.

A decision is not edited to change what it decided. A later decision changes
it, and the two status lines name each other.

D1 to D20 were written on 2026-09-27 from the history of the repository, from
`3b94bb5` (2024-02-02) to `d2151b1` (2026-09-18), and from the closed issues
and pull requests on GitHub. Most commit messages are short, so a reason
usually comes from a code comment, a workflow comment, the README or a comment
by a maintainer on GitHub. A decision that has no source for its reason says
"Reason not recorded".

A new decision gets the next number, a file of its own, and a row here.

| # | Decision | Status |
| --- | --- | --- |
| [D1](D001-iv-draws-images-with-terminal-graphics-and-never-as-text.md) | iv draws images with terminal graphics and never as text | Decided |
| [D2](D002-speed-is-not-a-goal.md) | Speed is not a goal | Decided |
| [D3](D003-svg-renders-with-xo-resvg.md) | SVG renders with xo/resvg | Decided. Amended by D35 |
| [D4](D004-the-command-line-is-parsed-with-xo-ox.md) | The command line is parsed with xo/ox | Decided |
| [D5](D005-libvips-decodes-the-formats-that-no-go-package-covers.md) | libvips decodes the formats that no Go package covers | Decided. Amended by D8. Amended by D56 |
| [D6](D006-iv-selects-a-decoder-by-the-mime-type-of-the-content.md) | iv selects a decoder by the mime type of the content | Decided. Amended by D17 |
| [D7](D007-an-external-command-is-found-in-path-when-a-decoder-first.md) | An external command is found in $PATH when a decoder first uses it | Decided. Amended by D18. Amended by D47 |
| [D8](D008-the-libvips-binding-is-cshum-vipsgen.md) | The libvips binding is cshum/vipsgen | Decided. Amends D5. Amended by D56 |
| [D9](D009-iv-is-cgo-code.md) | iv is cgo code | Decided. Amended by D28. Amended by D56. Amended by D68 |
| [D10](D010-decoders-and-encoders-register-themselves-and-one-pipeline.md) | Decoders and encoders register themselves, and one pipeline runs them | Decided |
| [D11](D011-test-data-has-one-folder-per-decoder-and-test-sh-renders-all.md) | Test data has one folder per decoder, and test.sh renders all of it | Decided |
| [D12](D012-a-test-skips-when-its-tool-its-library-support-or-its-file.md) | A test skips when its tool, its library support or its file is missing | Proposed. Amended by D27 |
| [D13](D013-test-data-is-checked-out-with-no-line-ending-conversion.md) | Test data is checked out with no line ending conversion | Decided |
| [D14](D014-ci-tests-on-linux-macos-and-windows-and-linux-runs-ubuntu-26.md) | CI tests on Linux, macOS and Windows, and Linux runs ubuntu-26.04 | Decided. Amended by D68. Amended by D71. Amended by D74 |
| [D15](D015-a-release-builds-for-linux-macos-and-windows.md) | A release builds for Linux, macOS and Windows | Decided. Amended by D75 |
| [D16](D016-markdown-html-and-web-pages-render-with-xo-blitz.md) | Markdown, HTML and web pages render with xo/blitz | Decided. Amended by D38 |
| [D17](D017-mime-detection-uses-libmagic-through-xo-magic.md) | Mime detection uses libmagic through xo/magic | Decided. Amends D6 |
| [D18](D018-mermaid-renders-in-process-with-xo-mermaid-on-wazero.md) | Mermaid renders in process with xo/mermaid on wazero | Decided. Amends D7. Amended by D36 |
| [D19](D019-iv-plays-one-animation-to-the-terminal-for-at-most-one.md) | iv plays one animation to the terminal, for at most one minute | Decided. Amended by D42. Amended by D43 |
| [D20](D020-the-go-directive-follows-the-newest-release-of-go.md) | The go directive follows the newest release of Go | Decided |
| [D21](D021-iv-is-set-up-for-coding-agents-as-every-xo-repository-is.md) | iv is set up for coding agents as every xo repository is | Decided. Amended by D70 |
| [D22](D022-an-image-reaches-the-encoder-in-the-form-that-it-already-has.md) | An image reaches the encoder in the form that it already has | Decided. Amended by D28. Amended by D33. Amended by D42. Amended by D43. Amended by D56. Amended by D62 |
| [D23](D023-a-jpeg-with-an-exif-orientation-a-cmyk-jpeg-and-an-animated.md) | A JPEG with an EXIF orientation, a CMYK JPEG and an animated PNG keep no bytes | Decided |
| [D24](D024-fg-and-border-set-the-colors-and-the-border-of-a-qr-code.md) | --fg and --border set the colors and the border of a QR code | Decided |
| [D25](D025-mermaid-bg-sets-the-background-in-the-mermaid-renderer.md) | --mermaid-bg sets the background in the mermaid renderer | Decided |
| [D26](D026-benchmarks-compare-the-releases-and-the-readme-holds-the.md) | Benchmarks compare the releases, and the README holds the numbers | Decided |
| [D27](D027-a-test-fails-when-what-it-needs-is-missing.md) | A test fails when what it needs is missing | Decided. Amends D12. Amended by D34. Amended by D47. Amended by D49. Amended by D56 |
| [D28](D028-mupdf-is-removed-and-calibre-libgxps-oov-psd-and-poppler.md) | mupdf is removed, and calibre, libgxps, oov/psd and poppler take its formats | Decided. Amends D9. Amends D22. Amended by D49 |
| [D29](D029-golangci-lint-checks-the-code-in-ci-with-the-rules-of-the-xo.md) | golangci-lint checks the code in CI, with the rules of the xo repositories | Decided |
| [D30](D030-a-png-or-a-jpeg-decodes-its-pixels-only-when-they-are-needed.md) | A PNG or a JPEG decodes its pixels only when they are needed | Decided |
| [D31](D031-the-code-follows-go-pedantry-where-the-two-disagreed.md) | The code follows go-pedantry where the two disagreed | Decided |
| [D32](D032-iv-is-built-for-64-bit-targets-only-and-has-no-static-build.md) | iv is built for 64-bit targets only, and has no static build | Decided |
| [D33](D033-kitty-gets-raw-pixels-compressed-with-zlib-when-they.md) | Kitty gets raw pixels compressed with zlib when they compress well | Decided. Amends D22 |
| [D34](D034-a-test-file-that-crashes-a-command-on-one-system-is-not.md) | A test file that crashes a command on one system is not decoded there | Decided. Amends D27. Amended by D49 |
| [D35](D035-svg-renders-with-okage-a-port-of-resvg-to-go.md) | SVG renders with okage, a port of resvg to Go | Decided. Amends D3 |
| [D36](D036-one-decoder-named-zuzu-draws-dot-and-mermaid.md) | One decoder named zuzu draws DOT and Mermaid | Decided. Amends D18 |
| [D37](D037-a-minimum-size-given-on-the-command-line-is-a-hard-floor.md) | A minimum size given on the command line is a hard floor | Decided |
| [D38](D038-a-tall-document-is-drawn-whole-and-cut-into-pages.md) | A tall document is drawn whole and cut into pages | Decided. Amends D16 |
| [D39](D039-blitz-colors-the-code-blocks-of-markdown-with-transit.md) | blitz colors the code blocks of Markdown with transit | Decided |
| [D40](D040-zuzu-draws-an-emoji-in-color.md) | zuzu draws an emoji in color | Decided |
| [D41](D041-a-lottie-draws-with-the-lottie-package-of-okage.md) | A lottie draws with the lottie package of okage | Decided |
| [D42](D042-a-kitty-terminal-that-can-play-an-animation-plays-it-itself.md) | A Kitty terminal that can play an animation plays it itself | Decided. Amends D19. Amends D22. Amended by D43 |
| [D43](D043-a-video-plays-at-its-own-speed-and-a-kitty-image-shows-each.md) | A video plays at its own speed, and a Kitty image shows each frame | Decided. Amends D19. Amends D22. Amends D42 |
| [D44](D044-zuzu-draws-a-vega-spec-and-reads-its-data-only-under-its.md) | zuzu draws a Vega spec, and reads its data only under its directory | Decided. Amended by D45. Amended by D46 |
| [D45](D045-zuzu-data-sets-the-directory-that-a-vega-spec-reads-its-data.md) | --zuzu-data sets the directory that a Vega spec reads its data from | Decided. Amends D44 |
| [D46](D046-zuzu-draws-a-vega-lite-spec-as-it-draws-a-vega-spec.md) | zuzu draws a Vega-Lite spec as it draws a Vega spec | Decided. Amends D44 |
| [D47](D047-the-binwalk-decoder-uses-the-walker-of-xo-magic.md) | The binwalk decoder uses the walker of xo/magic | Decided. Amends D7. Amends D27 |
| [D48](D048-okage-draws-font-previews-and-measures-the-text-of-the-cards.md) | okage draws font previews, and measures the text of the cards | Decided |
| [D49](D049-xo-ivy-draws-documents-ebooks-and-page-descriptions-in-go.md) | xo/ivy draws documents, ebooks and page descriptions in Go | Decided. Amends D27. Amends D28. Amends D34. Amended by D50 |
| [D50](D050-ivy-draws-every-pdf-and-asks-for-a-missing-password.md) | ivy draws every pdf, and asks for a missing password | Decided. Amends D49 |
| [D51](D051-a-spreadsheet-is-drawn-in-landscape-by-default.md) | A spreadsheet is drawn in landscape by default | Decided |
| [D52](D052-a-scheduled-workflow-keeps-the-aur-packages-current.md) | A scheduled workflow keeps the AUR packages current | Decided. Amended by D66 |
| [D53](D053-the-release-workflow-runs-only-for-a-version-tag.md) | The Release workflow runs only for a version tag | Decided. Amended by D76 |
| [D54](D054-a-script-makes-the-screenshots-of-the-readme-in-ghostty.md) | A script makes the screenshots of the README in Ghostty | Decided |
| [D55](D055-a-document-is-written-to-a-pdf-with-ivy-as-vectors.md) | A document is written to a pdf with ivy, as vectors | Decided. Amended by D67 |
| [D56](D056-pure-go-codecs-replace-libvips.md) | Pure Go codecs replace libvips | Decided. Amends D5. Amends D8. Amends D9. Amends D22. Amends D27. Amended by D57 |
| [D57](D057-the-decoders-convert-colors-to-srgb-with-the-icc-package-of.md) | The decoders convert colors to sRGB with the icc package of ivy | Decided. Amends D56 |
| [D58](D058-page-selects-a-top-level-image-of-a-heic-or-avif-file.md) | --page selects a top-level image of a heic or avif file | Decided |
| [D59](D059-the-verbose-output-says-which-image-of-a-dynamic-wallpaper.md) | The verbose output says which image of a dynamic wallpaper is shown | Decided |
| [D60](D060-the-verbose-output-holds-all-of-the-metadata-of-an-image.md) | The verbose output holds all of the metadata of an image file | Decided |
| [D61](D061-every-animated-format-plays-and-page-selects-a-frame.md) | Every animated format plays, and --page selects a frame | Decided. Amended by D63 |
| [D62](D062-jpegn-decodes-a-jpeg-and-a-large-one-at-a-fraction-of-its.md) | jpegn decodes a JPEG, and a large one at a fraction of its size | Decided. Amends D22 |
| [D63](D063-vpx-encodes-webp-and-nativewebp-is-gone.md) | vpx encodes webp, and nativewebp is gone | Decided. Amends D61 |
| [D64](D064-ivy-draws-latex-and-plain-tex-and-zuzu-draws-the-math-of.md) | ivy draws LaTeX and plain TeX, and zuzu draws the math of KaTeX | Decided |
| [D65](D065-zuzu-takes-the-emoji-font-and-the-time-when-it-parses.md) | zuzu takes the emoji font and the time when it parses | Decided |
| [D66](D066-a-scheduled-workflow-keeps-the-homebrew-formula-current.md) | A scheduled workflow keeps the Homebrew formula current | Decided. Amends D52. Amended by D69. Amended by D73 |
| [D67](D067-the-pdf-encoder-puts-an-image-on-a-page-with-okage-not-blitz.md) | The pdf encoder puts an image on a page with okage, not blitz | Decided. Amends D55 |
| [D68](D068-iv-builds-with-cgo-off-with-no-blitz-decoder.md) | iv builds with cgo off, with no blitz decoder | Decided. Amends D9. Amends D14 |
| [D69](D069-iv-moves-to-the-xo-organization.md) | iv moves to the xo organization | Decided. Amends D66 |
| [D70](D070-each-decision-is-a-file-of-its-own.md) | Each decision is a file of its own | Decided. Amends D21 |
| [D71](D071-the-linux-release-builds-on-ubuntu-24-04-for-glibc-2-39.md) | The Linux release builds on Ubuntu 24.04, for glibc 2.39 | Decided. Amends D14 |
| [D72](D072-iv-publishes-deb-and-rpm-packages-to-the-repositories-of-xo.md) | iv publishes deb and rpm packages to the repositories of xo | Decided |
| [D73](D073-the-homebrew-workflow-runs-at-minute-3.md) | The Homebrew workflow runs at minute 3 | Decided. Amends D66 |
| [D74](D074-the-macos-tests-run-in-a-workflow-started-by-hand.md) | The macOS tests run in a workflow started by hand | Decided. Amends D14. Amended by D77 |
| [D75](D075-the-macos-binaries-build-on-an-intel-runner.md) | The macOS binaries build on an Intel runner | Decided. Amends D15. Amended by D77 |
| [D76](D076-a-version-tag-publishes-the-release.md) | A version tag publishes the release | Decided. Amends D53 |
| [D77](D077-every-macos-job-runs-on-an-intel-runner.md) | Every macOS job runs on an Intel runner | Decided. Amends D74. Amends D75 |
