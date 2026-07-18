package ui

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"tetrisgo/game"
)

// ReadInput samples keyboard state into a game.Input for this tick.
func ReadInput() game.Input {
	in := game.Input{}

	// Horizontal: held keys drive MoveDir; engine applies DAS/ARR.
	left := ebiten.IsKeyPressed(ebiten.KeyArrowLeft) || ebiten.IsKeyPressed(ebiten.KeyA)
	right := ebiten.IsKeyPressed(ebiten.KeyArrowRight) || ebiten.IsKeyPressed(ebiten.KeyD)
	switch {
	case left && !right:
		in.MoveDir = -1
	case right && !left:
		in.MoveDir = 1
	}

	in.SoftDrop = ebiten.IsKeyPressed(ebiten.KeyArrowDown) || ebiten.IsKeyPressed(ebiten.KeyS)

	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) ||
		inpututil.IsKeyJustPressed(ebiten.KeyX) ||
		inpututil.IsKeyJustPressed(ebiten.KeyW) {
		in.Commands = append(in.Commands, game.CmdRotateCW)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyZ) || inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		in.Commands = append(in.Commands, game.CmdRotateCCW)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		in.Commands = append(in.Commands, game.CmdHardDrop)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		in.Commands = append(in.Commands, game.CmdRestart)
	}

	return in
}
