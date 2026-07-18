package game

// PieceView is a render-friendly view of the active piece.
type PieceView struct {
	Kind  Kind
	Cells []Point
}

// Snapshot is an immutable view of game state for rendering.
type Snapshot struct {
	Board    [Rows][Cols]Cell
	Active   *PieceView
	Next     Kind
	Score    int
	Level    int
	Lines    int
	GameOver bool
}

// Engine is the pure game state machine (no I/O).
type Engine struct {
	board  *Board
	bag    *Bag
	score  ScoreState
	active *Piece
	over   bool
	seed   uint64

	fallTicks int
	// horizontal DAS/ARR
	holdDir      int // -1 left, +1 right, 0 none
	dasTicks     int
	movedOnPress bool
}

// NewEngine creates a running game with the given RNG seed.
func NewEngine(seed uint64) *Engine {
	e := &Engine{
		board: NewBoard(),
		bag:   NewBag(seed),
		score: NewScoreState(),
		seed:  seed,
	}
	e.spawn()
	return e
}

// Restart resets the game using a derived seed so the sequence changes.
func (e *Engine) Restart() {
	e.seed++
	e.board = NewBoard()
	e.bag = NewBag(e.seed)
	e.score = NewScoreState()
	e.active = nil
	e.over = false
	e.fallTicks = 0
	e.holdDir = 0
	e.dasTicks = 0
	e.movedOnPress = false
	e.spawn()
}

// Snapshot returns the current state for drawing.
func (e *Engine) Snapshot() Snapshot {
	s := Snapshot{
		Board:    e.board.Cells(),
		Next:     e.bag.Next(),
		Score:    e.score.Score,
		Level:    e.score.Level,
		Lines:    e.score.Lines,
		GameOver: e.over,
	}
	if e.active != nil {
		s.Active = &PieceView{
			Kind:  e.active.Kind,
			Cells: e.active.Cells(),
		}
	}
	return s
}

// Step advances the simulation by one tick and applies player input.
func (e *Engine) Step(in Input) {
	if e.over {
		for _, c := range in.Commands {
			if c == CmdRestart {
				e.Restart()
				return
			}
		}
		return
	}

	for _, c := range in.Commands {
		switch c {
		case CmdRestart:
			e.Restart()
			return
		case CmdRotateCW:
			e.tryRotate(1)
		case CmdRotateCCW:
			e.tryRotate(-1)
		case CmdHardDrop:
			e.hardDrop()
			return
		}
	}

	e.applyHorizontal(in.MoveDir)

	interval := e.score.GravityTicks()
	if in.SoftDrop {
		interval = e.score.SoftDropTicks()
	}
	e.fallTicks++
	if e.fallTicks >= interval {
		e.fallTicks = 0
		if !e.tryShift(1, 0) {
			e.lockActive()
		} else if in.SoftDrop {
			e.score.AddSoftDrop(1)
		}
	}
}

func (e *Engine) applyHorizontal(dir int) {
	if dir == 0 {
		e.holdDir = 0
		e.dasTicks = 0
		e.movedOnPress = false
		return
	}
	if dir != e.holdDir {
		// Fresh press: move once immediately.
		e.holdDir = dir
		e.dasTicks = 0
		e.movedOnPress = true
		e.tryShift(0, dir)
		return
	}
	// Held same direction: DAS then ARR.
	e.dasTicks++
	if !e.movedOnPress {
		return
	}
	if e.dasTicks < DASTicks {
		return
	}
	// After DAS, move every ARRTicks.
	if (e.dasTicks-DASTicks)%ARRTicks == 0 {
		e.tryShift(0, dir)
	}
}

func (e *Engine) spawn() {
	kind := e.bag.Pop()
	p := Piece{
		Kind: kind,
		Rot:  0,
		Row:  SpawnRow,
		Col:  SpawnCol,
	}
	if e.board.Collides(p) {
		e.active = &p
		e.over = true
		return
	}
	e.active = &p
	e.fallTicks = 0
}

func (e *Engine) tryShift(dRow, dCol int) bool {
	if e.active == nil {
		return false
	}
	next := *e.active
	next.Row += dRow
	next.Col += dCol
	if e.board.Collides(next) {
		return false
	}
	e.active = &next
	return true
}

func (e *Engine) tryRotate(dir int) bool {
	if e.active == nil {
		return false
	}
	// O piece: rotation is a no-op but still "succeeds".
	if e.active.Kind == KindO {
		return true
	}
	base := *e.active
	base.Rot = ((base.Rot+dir)%4 + 4) % 4
	for _, kick := range simpleKicks {
		cand := base
		cand.Row += kick.Row
		cand.Col += kick.Col
		if !e.board.Collides(cand) {
			e.active = &cand
			return true
		}
	}
	return false
}

func (e *Engine) hardDrop() {
	if e.active == nil {
		return
	}
	cells := 0
	for e.tryShift(1, 0) {
		cells++
	}
	e.score.AddHardDrop(cells)
	e.lockActive()
}

func (e *Engine) lockActive() {
	if e.active == nil {
		return
	}
	e.board.Lock(*e.active)
	e.active = nil
	n := e.board.ClearLines()
	e.score.AddLines(n)
	e.spawn()
}

// ActiveForTest exposes the active piece for unit tests.
func (e *Engine) ActiveForTest() *Piece {
	return e.active
}

// BoardForTest exposes the board for unit tests.
func (e *Engine) BoardForTest() *Board {
	return e.board
}

// ForceActiveForTest replaces the active piece (tests).
func (e *Engine) ForceActiveForTest(p Piece) {
	e.active = &p
	e.over = false
}

// ScoreForTest exposes score state for unit tests.
func (e *Engine) ScoreForTest() ScoreState {
	return e.score
}
