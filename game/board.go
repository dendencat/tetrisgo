package game

// Board is the settled playfield.
type Board struct {
	cells [Rows][Cols]Cell
}

// NewBoard returns an empty board.
func NewBoard() *Board {
	return &Board{}
}

// CellAt returns the cell at row/col. Out of bounds yields Empty.
func (b *Board) CellAt(row, col int) Cell {
	if row < 0 || row >= Rows || col < 0 || col >= Cols {
		return Empty
	}
	return b.cells[row][col]
}

// Cells returns a copy of the board grid for snapshots.
func (b *Board) Cells() [Rows][Cols]Cell {
	return b.cells
}

// Collides reports whether placing the piece would overlap blocks or leave bounds.
// Rows above the board (row < 0) are allowed (spawn buffer); sides and floor are solid.
func (b *Board) Collides(p Piece) bool {
	for _, c := range p.Cells() {
		if c.Col < 0 || c.Col >= Cols || c.Row >= Rows {
			return true
		}
		if c.Row < 0 {
			continue // above visible field is free
		}
		if b.cells[c.Row][c.Col].Occupied() {
			return true
		}
	}
	return false
}

// Lock writes the piece into the board. Cells above the visible field are skipped.
func (b *Board) Lock(p Piece) {
	cell := Cell(p.Kind)
	for _, c := range p.Cells() {
		if c.Row >= 0 && c.Row < Rows && c.Col >= 0 && c.Col < Cols {
			b.cells[c.Row][c.Col] = cell
		}
	}
}

// ClearLines removes full rows, shifts above down, and returns how many were cleared.
func (b *Board) ClearLines() int {
	cleared := 0
	write := Rows - 1
	for read := Rows - 1; read >= 0; read-- {
		if rowFull(b.cells[read]) {
			cleared++
			continue
		}
		if write != read {
			b.cells[write] = b.cells[read]
		}
		write--
	}
	for r := write; r >= 0; r-- {
		for c := 0; c < Cols; c++ {
			b.cells[r][c] = Empty
		}
	}
	return cleared
}

func rowFull(row [Cols]Cell) bool {
	for _, cell := range row {
		if !cell.Occupied() {
			return false
		}
	}
	return true
}

// FillRowForTest fills an entire row with the given cell (tests only).
func (b *Board) FillRowForTest(row int, cell Cell) {
	if row < 0 || row >= Rows {
		return
	}
	for c := 0; c < Cols; c++ {
		b.cells[row][c] = cell
	}
}

// SetCellForTest sets a single cell (tests only).
func (b *Board) SetCellForTest(row, col int, cell Cell) {
	if row < 0 || row >= Rows || col < 0 || col >= Cols {
		return
	}
	b.cells[row][col] = cell
}
