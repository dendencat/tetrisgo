package game

import "testing"

func TestAllShapesHaveFourCells(t *testing.T) {
	for _, k := range AllKinds() {
		for rot := 0; rot < 4; rot++ {
			s := Shape(k, rot)
			if len(s) != 4 {
				t.Fatalf("kind=%d rot=%d cells=%d want 4", k, rot, len(s))
			}
		}
	}
}

func TestORotationInvariant(t *testing.T) {
	base := Shape(KindO, 0)
	for rot := 1; rot < 4; rot++ {
		s := Shape(KindO, rot)
		if !samePoints(base, s) {
			t.Fatalf("O rotation %d differs from 0", rot)
		}
	}
}

func TestPieceCellsOffset(t *testing.T) {
	p := Piece{Kind: KindT, Rot: 0, Row: 5, Col: 2}
	cells := p.Cells()
	if len(cells) != 4 {
		t.Fatalf("cells=%d", len(cells))
	}
	// T spawn local includes (0,1) -> absolute (5,3)
	found := false
	for _, c := range cells {
		if c.Row == 5 && c.Col == 3 {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected absolute cell (5,3) in %v", cells)
	}
}

func samePoints(a, b []Point) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
