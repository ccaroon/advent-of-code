package day02

import "aoc26/puzzle"

type Day02 puzzle.Puzzle[int]

const (
	title  = "Fulminating Farmland"
	dayNum = 02
)

func New(part int, input []string) *Day02 {
	return &Day02{
		Title: title,
		Day:   dayNum,
		Part:  part,
		Input: input,
	}
}

func (day *Day02) GetPart() int {
	return day.Part
}
