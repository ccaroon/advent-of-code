package day09

import "fmt"

func (day *Day09) SolvePart1() error {
	mBoard := NewMainBoard(day.Input)

	mBoard.Repair()
	mBoard.CalcPrintTime()

	day.Answer = mBoard.printTime

	return nil
}

func (day *Day09) SolvePart2() error {
	return fmt.Errorf("Day #09 - Part 2 - Not implemented!")
}
