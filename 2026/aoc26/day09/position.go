package day09

import "fmt"

type Position struct {
	row, col int
}

func (pos *Position) Above() Position {
	return Position{
		row: pos.row - 1,
		col: pos.col,
	}
}

func (pos *Position) Below() Position {
	return Position{
		row: pos.row + 1,
		col: pos.col,
	}
}

func (pos *Position) Left() Position {
	return Position{
		row: pos.row,
		col: pos.col - 1,
	}
}

func (pos *Position) Right() Position {
	return Position{
		row: pos.row,
		col: pos.col + 1,
	}
}

func (pos *Position) String() string {
	return fmt.Sprintf("(%d,%d)", pos.row, pos.col)
}
