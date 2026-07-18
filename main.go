package main

import (
	"fmt"
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"tetrisgo/ui"
)

func main() {
	ebiten.SetWindowSize(ui.WindowWidth, ui.WindowHeight)
	ebiten.SetWindowTitle("TetrisGo")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	app := ui.NewApp()
	if err := ebiten.RunGame(app); err != nil {
		log.Fatal(fmt.Errorf("run game: %w", err))
	}
}
