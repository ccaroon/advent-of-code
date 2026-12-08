package day06

import "aoc26/puzzle"

type Day06 puzzle.Puzzle[int]

const (
	title  = "Obscured Airfield"
	dayNum = 6
)

func New(part int, input []string) *Day06 {
	return &Day06{
		Title: title,
		Day:   dayNum,
		Part:  part,
		Input: input,
	}
}

func (day *Day06) GetPart() int {
	return day.Part
}
