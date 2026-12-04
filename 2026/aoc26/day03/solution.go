package day03

import "fmt"

func (day *Day03) SolvePart1() error {
	forest := NewForest(day.Input)
	// forest.PrintAreaMap()
	day.Answer = forest.CountTreeSquares()

	return nil
}

func (day *Day03) SolvePart2() error {
	return fmt.Errorf("Day #03 - Part 2 - Not implemented!")
}
