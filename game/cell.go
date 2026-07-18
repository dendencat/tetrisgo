package game

// Cell is a board cell. Zero means empty; non-zero stores a Kind for coloring.
type Cell uint8

// Empty is an unoccupied cell.
const Empty Cell = 0

// Occupied reports whether the cell holds a locked block.
func (c Cell) Occupied() bool {
	return c != Empty
}

// Kind returns the tetromino kind stored in this cell, or 0 if empty.
func (c Cell) Kind() Kind {
	return Kind(c)
}
