package ui

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"tetrisgo/game"
)

// DrawFrame renders a full game snapshot.
func DrawFrame(screen *ebiten.Image, snap game.Snapshot) {
	screen.Fill(ColorBackground)

	drawTitle(screen)
	drawBoard(screen, snap)
	drawHUD(screen, snap)

	if snap.GameOver {
		drawGameOver(screen)
	}
}

func drawTitle(screen *ebiten.Image) {
	ebitenutil.DebugPrintAt(screen, "TETRISGO", BoardOffsetX, 12)
}

func drawBoard(screen *ebiten.Image, snap game.Snapshot) {
	w := float32(game.Cols * TileSize)
	h := float32(game.Rows * TileSize)
	ox := float32(BoardOffsetX)
	oy := float32(BoardOffsetY)

	// Board background
	vector.FillRect(screen, ox, oy, w, h, ColorBoardBG, false)

	// Grid lines
	for c := 0; c <= game.Cols; c++ {
		x := ox + float32(c*TileSize)
		vector.StrokeLine(screen, x, oy, x, oy+h, 1, ColorGrid, false)
	}
	for r := 0; r <= game.Rows; r++ {
		y := oy + float32(r*TileSize)
		vector.StrokeLine(screen, ox, y, ox+w, y, 1, ColorGrid, false)
	}

	// Border
	vector.StrokeRect(screen, ox-1, oy-1, w+2, h+2, 2, ColorBorder, false)

	// Settled cells
	for r := 0; r < game.Rows; r++ {
		for c := 0; c < game.Cols; c++ {
			cell := snap.Board[r][c]
			if !cell.Occupied() {
				continue
			}
			drawBlock(screen, BoardOffsetX+c*TileSize, BoardOffsetY+r*TileSize, KindColor(cell.Kind()))
		}
	}

	// Active piece
	if snap.Active != nil {
		clr := KindColor(snap.Active.Kind)
		for _, p := range snap.Active.Cells {
			if p.Row < 0 || p.Row >= game.Rows || p.Col < 0 || p.Col >= game.Cols {
				continue
			}
			drawBlock(screen, BoardOffsetX+p.Col*TileSize, BoardOffsetY+p.Row*TileSize, clr)
		}
	}
}

func drawBlock(screen *ebiten.Image, x, y int, fill color.RGBA) {
	const pad = 1
	fx := float32(x + pad)
	fy := float32(y + pad)
	s := float32(TileSize - pad*2)
	vector.FillRect(screen, fx, fy, s, s, fill, false)

	// Neon edge highlight (top/left lighter)
	hi := color.RGBA{R: 255, G: 255, B: 255, A: 90}
	vector.StrokeLine(screen, fx, fy, fx+s, fy, 1, hi, false)
	vector.StrokeLine(screen, fx, fy, fx, fy+s, 1, hi, false)
	// bottom/right dim
	lo := color.RGBA{R: 0, G: 0, B: 0, A: 100}
	vector.StrokeLine(screen, fx, fy+s, fx+s, fy+s, 1, lo, false)
	vector.StrokeLine(screen, fx+s, fy, fx+s, fy+s, 1, lo, false)
}

func drawHUD(screen *ebiten.Image, snap game.Snapshot) {
	x := HUDOffsetX
	y := HUDOffsetY

	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("SCORE  %d", snap.Score), x, y)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("LEVEL  %d", snap.Level), x, y+24)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("LINES  %d", snap.Lines), x, y+48)

	ebitenutil.DebugPrintAt(screen, "NEXT", x, y+88)
	drawNext(screen, x, y+108, snap.Next)

	ebitenutil.DebugPrintAt(screen, "CONTROLS", x, y+240)
	ebitenutil.DebugPrintAt(screen, "←→ move", x, y+260)
	ebitenutil.DebugPrintAt(screen, "↑/X rotate", x, y+276)
	ebitenutil.DebugPrintAt(screen, "↓ soft", x, y+292)
	ebitenutil.DebugPrintAt(screen, "SPC hard", x, y+308)
	ebitenutil.DebugPrintAt(screen, "R restart", x, y+324)
}

func drawNext(screen *ebiten.Image, x, y int, kind game.Kind) {
	box := float32(NextBoxSize)
	vector.FillRect(screen, float32(x), float32(y), box, box, ColorBoardBG, false)
	vector.StrokeRect(screen, float32(x), float32(y), box, box, 1, ColorBorder, false)

	shape := game.Shape(kind, 0)
	if len(shape) == 0 {
		return
	}
	// Center the shape in the box.
	minR, minC := shape[0].Row, shape[0].Col
	maxR, maxC := minR, minC
	for _, p := range shape {
		if p.Row < minR {
			minR = p.Row
		}
		if p.Col < minC {
			minC = p.Col
		}
		if p.Row > maxR {
			maxR = p.Row
		}
		if p.Col > maxC {
			maxC = p.Col
		}
	}
	w := maxC - minC + 1
	h := maxR - minR + 1
	originX := x + (NextBoxSize-w*TileSize)/2
	originY := y + (NextBoxSize-h*TileSize)/2
	clr := KindColor(kind)
	for _, p := range shape {
		bx := originX + (p.Col-minC)*TileSize
		by := originY + (p.Row-minR)*TileSize
		drawBlock(screen, bx, by, clr)
	}
}

func drawGameOver(screen *ebiten.Image) {
	msg := "GAME OVER — press R"
	// Center-ish over the board
	ebitenutil.DebugPrintAt(screen, msg, BoardOffsetX+40, BoardOffsetY+game.Rows*TileSize/2)
}
