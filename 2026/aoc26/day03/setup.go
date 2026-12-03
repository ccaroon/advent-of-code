package day03

import "aoc26/puzzle"

type Day03 puzzle.Puzzle[int]

const (
	title  = "Foggy Forest"
	dayNum = 3
)

func New(part int, input []string) *Day03 {
	return &Day03{
		Title: title,
		Day:   dayNum,
		Part:  part,
		Input: input,
	}
}

func (day *Day03) GetPart() int {
	return day.Part
}
