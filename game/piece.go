package game

// Kind identifies a tetromino type (also used as Cell color key).
type Kind uint8

// Tetromino kinds (1-based so zero Cell remains Empty).
const (
	KindI Kind = 1
	KindJ Kind = 2
	KindL Kind = 3
	KindO Kind = 4
	KindS Kind = 5
	KindT Kind = 6
	KindZ Kind = 7
)

// NumKinds is the number of distinct tetromino types.
const NumKinds = 7

// Point is a row/col offset in piece-local coordinates.
type Point struct {
	Row int
	Col int
}

// Piece is an active falling tetromino.
type Piece struct {
	Kind Kind
	Rot  int // 0..3
	Row  int // board row of local origin
	Col  int // board col of local origin
}

// AllKinds returns the seven tetromino kinds in bag order.
func AllKinds() []Kind {
	return []Kind{KindI, KindJ, KindL, KindO, KindS, KindT, KindZ}
}

// Cells returns absolute board positions occupied by the piece.
func (p Piece) Cells() []Point {
	local := Shape(p.Kind, p.Rot)
	out := make([]Point, len(local))
	for i, c := range local {
		out[i] = Point{Row: p.Row + c.Row, Col: p.Col + c.Col}
	}
	return out
}

// Shape returns the four local cells for kind at rotation (0..3).
func Shape(kind Kind, rot int) []Point {
	rot = ((rot % 4) + 4) % 4
	idx := int(kind) - 1
	if idx < 0 || idx >= NumKinds {
		return nil
	}
	return shapes[idx][rot]
}

// shapes is a lookup table: [kindIndex][rotation]cells.
// Coordinates are relative to a local origin chosen so spawn at (0,3) looks centered.
// Predefined rotations avoid runtime matrix math and normalization bugs.
var shapes = [NumKinds][4][]Point{
	// I
	{
		{{0, 0}, {0, 1}, {0, 2}, {0, 3}},
		{{0, 2}, {1, 2}, {2, 2}, {3, 2}},
		{{1, 0}, {1, 1}, {1, 2}, {1, 3}},
		{{0, 1}, {1, 1}, {2, 1}, {3, 1}},
	},
	// J
	{
		{{0, 0}, {1, 0}, {1, 1}, {1, 2}},
		{{0, 1}, {0, 2}, {1, 1}, {2, 1}},
		{{1, 0}, {1, 1}, {1, 2}, {2, 2}},
		{{0, 1}, {1, 1}, {2, 0}, {2, 1}},
	},
	// L
	{
		{{0, 2}, {1, 0}, {1, 1}, {1, 2}},
		{{0, 1}, {1, 1}, {2, 1}, {2, 2}},
		{{1, 0}, {1, 1}, {1, 2}, {2, 0}},
		{{0, 0}, {0, 1}, {1, 1}, {2, 1}},
	},
	// O
	{
		{{0, 1}, {0, 2}, {1, 1}, {1, 2}},
		{{0, 1}, {0, 2}, {1, 1}, {1, 2}},
		{{0, 1}, {0, 2}, {1, 1}, {1, 2}},
		{{0, 1}, {0, 2}, {1, 1}, {1, 2}},
	},
	// S
	{
		{{0, 1}, {0, 2}, {1, 0}, {1, 1}},
		{{0, 1}, {1, 1}, {1, 2}, {2, 2}},
		{{1, 1}, {1, 2}, {2, 0}, {2, 1}},
		{{0, 0}, {1, 0}, {1, 1}, {2, 1}},
	},
	// T
	{
		{{0, 1}, {1, 0}, {1, 1}, {1, 2}},
		{{0, 1}, {1, 1}, {1, 2}, {2, 1}},
		{{1, 0}, {1, 1}, {1, 2}, {2, 1}},
		{{0, 1}, {1, 0}, {1, 1}, {2, 1}},
	},
	// Z
	{
		{{0, 0}, {0, 1}, {1, 1}, {1, 2}},
		{{0, 2}, {1, 1}, {1, 2}, {2, 1}},
		{{1, 0}, {1, 1}, {2, 1}, {2, 2}},
		{{0, 1}, {1, 0}, {1, 1}, {2, 0}},
	},
}

// Simple kick offsets tried in order for wall kicks (SRS-lite).
// TODO: full SRS kick tables for Guideline compliance.
var simpleKicks = []Point{
	{0, 0},
	{0, -1},
	{0, 1},
	{-1, 0},
	{1, 0},
	{0, -2},
	{0, 2},
	{-2, 0},
}
