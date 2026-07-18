package game

import "testing"

func TestBoardCollidesOutOfBounds(t *testing.T) {
	b := NewBoard()
	// I horizontal spans local cols 0..3.
	p := Piece{Kind: KindI, Rot: 0, Row: 0, Col: -1}
	if !b.Collides(p) {
		t.Fatal("expected collision when piece is past left wall")
	}
	p.Col = Cols - 2 // cells at Cols-2 .. Cols+1 → past right wall
	if !b.Collides(p) {
		t.Fatal("expected collision when piece is past right wall")
	}
	// Floor
	p = Piece{Kind: KindO, Rot: 0, Row: Rows - 1, Col: 3}
	if !b.Collides(p) {
		t.Fatal("expected collision when piece is past floor")
	}
}

func TestBoardLockAndCollide(t *testing.T) {
	b := NewBoard()
	p := Piece{Kind: KindO, Rot: 0, Row: 18, Col: 3}
	if b.Collides(p) {
		t.Fatal("O at bottom should fit")
	}
	b.Lock(p)
	if !b.Collides(p) {
		t.Fatal("expected collision after lock at same place")
	}
	if b.CellAt(18, 4) == Empty {
		t.Fatal("locked cell should be occupied")
	}
}

func TestClearLinesSingle(t *testing.T) {
	b := NewBoard()
	b.FillRowForTest(Rows-1, Cell(KindI))
	n := b.ClearLines()
	if n != 1 {
		t.Fatalf("cleared=%d want 1", n)
	}
	for c := 0; c < Cols; c++ {
		if b.CellAt(Rows-1, c).Occupied() {
			t.Fatal("bottom row should be empty after clear")
		}
	}
}

func TestClearLinesShift(t *testing.T) {
	b := NewBoard()
	// Put a block on row 18, fill row 19 fully.
	b.SetCellForTest(18, 0, Cell(KindT))
	b.FillRowForTest(19, Cell(KindI))
	n := b.ClearLines()
	if n != 1 {
		t.Fatalf("cleared=%d want 1", n)
	}
	if b.CellAt(19, 0) != Cell(KindT) {
		t.Fatalf("block should have shifted down, got %v", b.CellAt(19, 0))
	}
}

func TestClearLinesTetris(t *testing.T) {
	b := NewBoard()
	for r := Rows - 4; r < Rows; r++ {
		b.FillRowForTest(r, Cell(KindI))
	}
	n := b.ClearLines()
	if n != 4 {
		t.Fatalf("cleared=%d want 4", n)
	}
}

func TestAboveBoardAllowed(t *testing.T) {
	b := NewBoard()
	// I horizontal at row -1 should not collide (spawn buffer).
	p := Piece{Kind: KindI, Rot: 0, Row: -1, Col: 3}
	if b.Collides(p) {
		t.Fatal("cells above board should be free")
	}
}
