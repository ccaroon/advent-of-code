package day04

import "aoc26/puzzle"

type Day04 puzzle.Puzzle[int]

const (
	title  = "Perilous Pier"
	dayNum = 4
)

func New(part int, input []string) *Day04 {
	return &Day04{
		Title: title,
		Day:   dayNum,
		Part:  part,
		Input: input,
	}
}

func (day *Day04) GetPart() int {
	return day.Part
}
