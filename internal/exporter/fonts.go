package exporter

import (
	_ "embed"
)

//go:embed fonts/regular.ttf
var FontRegular []byte

//go:embed fonts/bold.ttf
var FontBold []byte

//go:embed fonts/mono.ttf
var FontMono []byte
