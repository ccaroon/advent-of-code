package day07

import "aoc26/puzzle"

type Day07 puzzle.Puzzle[string]

const (
	title  = "Lava Flows"
	dayNum = 7
)

func New(part int, input []string) *Day07 {
	return &Day07{
		Title: title,
		Day:   dayNum,
		Part:  part,
		Input: input,
	}
}

func (day *Day07) GetPart() int {
	return day.Part
}
