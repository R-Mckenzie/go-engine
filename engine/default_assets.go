package engine

import "embed"

//go:embed assets/ProggyClean.ttf assets/ui9slice.png
var defaultUIFS embed.FS

const (
	defaultUIFontPath = "assets/ProggyClean.ttf"
	defaultUISkinPath = "assets/ui9slice.png"
)
