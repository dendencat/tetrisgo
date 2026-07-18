package game

import "testing"

func TestHardDropLocksAndSpawns(t *testing.T) {
	e := NewEngine(99)
	before := e.ActiveForTest().Kind
	e.Step(Input{Commands: []Command{CmdHardDrop}})
	// After hard drop, a new piece should be active (or game over).
	if e.Snapshot().GameOver {
		return
	}
	if e.ActiveForTest() == nil {
		t.Fatal("expected new active piece after lock")
	}
	// Board should have some locked cells of the previous kind.
	found := false
	for r := 0; r < Rows; r++ {
		for c := 0; c < Cols; c++ {
			if e.BoardForTest().CellAt(r, c) == Cell(before) {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("expected locked cells of hard-dropped piece")
	}
}

func TestLineClearAwardsScore(t *testing.T) {
	e := NewEngine(1)
	// Fill bottom row except one hole, drop a piece that fills it is hard;
	// instead: fill 4 full rows and lock nothing — call Clear via lock of empty?
	// Directly fill board and use ForceActive + lock path.
	b := e.BoardForTest()
	for r := Rows - 4; r < Rows; r++ {
		b.FillRowForTest(r, Cell(KindI))
	}
	// Force a piece above and hard drop onto full lines... actually
	// ClearLines runs on lock. Lock a piece that doesn't collide with full rows.
	// Simpler: put piece at row 0 and manually clear by locking after filling.
	// Use lockActive path: fill rows, force active O high, hard drop won't clear
	// those rows if O doesn't land on them... ClearLines clears full rows regardless
	// of where we lock.
	e.ForceActiveForTest(Piece{Kind: KindO, Rot: 0, Row: 0, Col: 3})
	e.Step(Input{Commands: []Command{CmdHardDrop}})
	if e.ScoreForTest().Lines != 4 {
		t.Fatalf("lines=%d want 4", e.ScoreForTest().Lines)
	}
	if e.ScoreForTest().Score < ScoreTetris {
		t.Fatalf("score=%d want at least %d", e.ScoreForTest().Score, ScoreTetris)
	}
}

func TestGameOverSpawn(t *testing.T) {
	e := NewEngine(3)
	b := e.BoardForTest()
	// Checker that is full of blocks but no complete "clear all" — every cell filled
	// means ClearLines will clear everything. So leave holes so lines don't clear,
	// but spawn region is blocked.
	for r := 0; r < Rows; r++ {
		for c := 0; c < Cols; c++ {
			if c != 0 {
				b.SetCellForTest(r, c, Cell(KindT))
			}
		}
	}
	// Spawn at col 3 is blocked.
	e.ForceActiveForTest(Piece{Kind: KindI, Rot: 0, Row: 10, Col: 0})
	// Move to lock without clearing: hard drop in col 0 hole
	e.Step(Input{Commands: []Command{CmdHardDrop}})
	snap := e.Snapshot()
	if !snap.GameOver {
		t.Fatal("expected game over when spawn collides")
	}
}

func TestRestartClearsGameOver(t *testing.T) {
	e := NewEngine(4)
	// Force over
	e.ForceActiveForTest(Piece{Kind: KindI, Rot: 0, Row: 0, Col: 0})
	// Fill spawn area
	b := e.BoardForTest()
	for r := 0; r < 4; r++ {
		for c := 0; c < Cols; c++ {
			if c != 0 {
				b.SetCellForTest(r, c, Cell(KindJ))
			}
		}
	}
	e.Step(Input{Commands: []Command{CmdHardDrop}})
	if !e.Snapshot().GameOver {
		t.Fatal("precondition: game over")
	}
	e.Step(Input{Commands: []Command{CmdRestart}})
	if e.Snapshot().GameOver {
		t.Fatal("restart should clear game over")
	}
	if e.ActiveForTest() == nil {
		t.Fatal("restart should spawn a piece")
	}
}

func TestMoveLeftRight(t *testing.T) {
	e := NewEngine(5)
	col := e.ActiveForTest().Col
	e.Step(Input{MoveDir: -1})
	if e.ActiveForTest().Col != col-1 {
		t.Fatalf("col=%d want %d", e.ActiveForTest().Col, col-1)
	}
	e.Step(Input{MoveDir: 1})
	if e.ActiveForTest().Col != col {
		t.Fatalf("col=%d want %d", e.ActiveForTest().Col, col)
	}
}

func TestRotateCW(t *testing.T) {
	e := NewEngine(6)
	// Use T piece for visible rotation
	e.ForceActiveForTest(Piece{Kind: KindT, Rot: 0, Row: 5, Col: 3})
	e.Step(Input{Commands: []Command{CmdRotateCW}})
	if e.ActiveForTest().Rot != 1 {
		t.Fatalf("rot=%d want 1", e.ActiveForTest().Rot)
	}
}
