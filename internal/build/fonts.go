package build

import (
	_ "embed"

	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/goregular"
)

type fontFaces struct {
	regular    []byte
	bold       []byte
	italic     []byte
	boldItalic []byte
}

//go:embed fonts/Roboto-Regular.ttf
var robotoRegular []byte

//go:embed fonts/Roboto-Bold.ttf
var robotoBold []byte

//go:embed fonts/Roboto-Italic.ttf
var robotoItalic []byte

//go:embed fonts/Roboto-BoldItalic.ttf
var robotoBoldItalic []byte

func fontFamily(name string) (fontFaces, bool) {
	switch name {
	case "Roboto":
		return fontFaces{
			regular: robotoRegular, bold: robotoBold, italic: robotoItalic, boldItalic: robotoBoldItalic,
		}, true
	case "ResumeSans":
		return fontFaces{
			regular: goregular.TTF, bold: gobold.TTF, italic: goitalic.TTF, boldItalic: gobolditalic.TTF,
		}, true
	default:
		return fontFaces{}, false
	}
}
