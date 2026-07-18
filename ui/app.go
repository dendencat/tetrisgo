package ui

import (
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"tetrisgo/game"
)

// App implements ebiten.Game and drives the pure engine.
type App struct {
	engine *game.Engine
}

// NewApp creates the UI app with a time-based seed.
func NewApp() *App {
	seed := uint64(time.Now().UnixNano())
	return &App{engine: game.NewEngine(seed)}
}

// Update advances one game tick.
func (a *App) Update() error {
	a.engine.Step(ReadInput())
	return nil
}

// Draw renders the current snapshot.
func (a *App) Draw(screen *ebiten.Image) {
	DrawFrame(screen, a.engine.Snapshot())
}

// Layout returns the logical screen size.
func (a *App) Layout(outsideWidth, outsideHeight int) (int, int) {
	return WindowWidth, WindowHeight
}
