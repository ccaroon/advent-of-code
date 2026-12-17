package day09

import (
	"fmt"
	"strings"
)

func (day *Day09) SolvePart1() error {
	mBoard := NewMainBoard(day.Input)

	// rows, cols := mBoard.Dimensions()
	// fmt.Printf("%d,%d\n", mBoard.rows, mBoard.cols)

	mBoard.Print()
	mBoard.Repair()
	fmt.Println(strings.Repeat("-", mBoard.cols))
	mBoard.Print()
	mBoard.CalcPrintTime()

	day.Answer = mBoard.printTime

	return nil
}

func (day *Day09) SolvePart2() error {
	return fmt.Errorf("Day #09 - Part 2 - Not implemented!")
}
