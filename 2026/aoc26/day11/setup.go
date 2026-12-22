package day11

import "aoc26/puzzle"

type Day11 puzzle.Puzzle[int]

const (
	title  = "Sprawling Warehouse"
	dayNum = 11
)

func New(part int, input []string) *Day11 {
	return &Day11{
		Title: title,
		Day:   dayNum,
		Part:  part,
		Input: input,
	}
}

func (day *Day11) GetPart() int {
	return day.Part
}
