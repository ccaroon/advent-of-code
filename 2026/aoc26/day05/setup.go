package day05

import "aoc26/puzzle"

type Day05 puzzle.Puzzle[int]

const (
	title  = "Rhythmic Factory"
	dayNum = 5
)

func New(part int, input []string) *Day05 {
	return &Day05{
		Title: title,
		Day:   dayNum,
		Part:  part,
		Input: input,
	}
}

func (day *Day05) GetPart() int {
	return day.Part
}
