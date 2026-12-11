package day09

import "aoc26/puzzle"

type Day09 puzzle.Puzzle[int]

const (
	title  = "Peaceful Parlor"
	dayNum = 9
)

func New(part int, input []string) *Day09 {
	return &Day09{
		Title: title,
		Day:   dayNum,
		Part:  part,
		Input: input,
	}
}

func (day *Day09) GetPart() int {
	return day.Part
}
