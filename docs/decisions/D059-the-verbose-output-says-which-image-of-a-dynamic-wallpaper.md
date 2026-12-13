# D59. The verbose output says which image of a dynamic wallpaper is shown

Status: Decided.

A maintainer found on 2026-11-20 that `heic/dome.heic` and
`heic/cyberpunk.heic` are dynamic wallpapers of macOS, and asked that `-v`
show this metadata for the page that is shown.

- The XMP of the primary image holds a property of the namespace
  `apple_desktop`: `h24` names the time of the day of each image, `solar`
  the position of the sun, and `apr` only the images of the light and the
  dark appearance. Its value is a binary property list in base64, which
  `howett.net/plist` reads.
- The `heic` and `avif` decoders read the XMP with `RawXMP` of the codec,
  from the file as it was, because the XMP belongs to the primary image.
  `heif.Select` gives the index of the image that is shown.
- `dome.heic` names its first image for the light appearance, from 00:00,
  and its second for the dark appearance, from 12:00. `cyberpunk.heic` has 12
  images, from 00:00 to 23:00, and names images 4 and 10 for the light and
  the dark appearance.
