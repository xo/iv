// Package all registers every iv encoder.
package all

import (
	// each package registers its encoder from init
	_ "github.com/xo/iv/encoder/avif"
	_ "github.com/xo/iv/encoder/gif"
	_ "github.com/xo/iv/encoder/heic"
	_ "github.com/xo/iv/encoder/jpeg"
	_ "github.com/xo/iv/encoder/jpeg2000"
	_ "github.com/xo/iv/encoder/jxl"
	_ "github.com/xo/iv/encoder/pdf"
	_ "github.com/xo/iv/encoder/png"
	_ "github.com/xo/iv/encoder/rasterm"
	_ "github.com/xo/iv/encoder/tiff"
	_ "github.com/xo/iv/encoder/webp"
)
