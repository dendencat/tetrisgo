package ui

import (
	"image/color"

	"tetrisgo/game"
)

// Layout and visual constants (dark neon aesthetic).
const (
	TileSize     = 28
	BoardOffsetX = 24
	BoardOffsetY = 48
	HUDOffsetX   = BoardOffsetX + game.Cols*TileSize + 24
	HUDOffsetY   = BoardOffsetY

	WindowWidth  = 480
	WindowHeight = 640

	// Next preview box
	NextBoxSize = TileSize * 4
)

// Colors for the dark neon theme.
var (
	ColorBackground = color.RGBA{R: 0x0a, G: 0x0a, B: 0x12, A: 0xff}
	ColorGrid       = color.RGBA{R: 0x28, G: 0x28, B: 0x40, A: 0xff}
	ColorBoardBG    = color.RGBA{R: 0x10, G: 0x10, B: 0x1c, A: 0xff}
	ColorBorder     = color.RGBA{R: 0x40, G: 0xe0, B: 0xff, A: 0xff}
	ColorHUDText    = color.RGBA{R: 0xc0, G: 0xf0, B: 0xff, A: 0xff}
	ColorGameOver   = color.RGBA{R: 0xff, G: 0x40, B: 0x80, A: 0xff}
	ColorBlockEdge  = color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x55}
)

// KindColor returns the neon fill color for a tetromino kind.
func KindColor(k game.Kind) color.RGBA {
	switch k {
	case game.KindI:
		return color.RGBA{R: 0x00, G: 0xf0, B: 0xf0, A: 0xff}
	case game.KindJ:
		return color.RGBA{R: 0x20, G: 0x60, B: 0xff, A: 0xff}
	case game.KindL:
		return color.RGBA{R: 0xff, G: 0x9f, B: 0x00, A: 0xff}
	case game.KindO:
		return color.RGBA{R: 0xf0, G: 0xf0, B: 0x00, A: 0xff}
	case game.KindS:
		return color.RGBA{R: 0x20, G: 0xf0, B: 0x20, A: 0xff}
	case game.KindT:
		return color.RGBA{R: 0xc0, G: 0x40, B: 0xff, A: 0xff}
	case game.KindZ:
		return color.RGBA{R: 0xf0, G: 0x20, B: 0x40, A: 0xff}
	default:
		return color.RGBA{R: 0x80, G: 0x80, B: 0x80, A: 0xff}
	}
}
