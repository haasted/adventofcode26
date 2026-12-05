package main

type vector struct {
	x, y int
}

func (v vector) rotate90DegreesClockwise() vector {
	return vector{v.y, -v.x}
}

// Use the vector to travel from one cell to another
func (v vector) applyToCell(p coord) coord {
	return coord{p.x + v.x, p.y + v.y}
}
