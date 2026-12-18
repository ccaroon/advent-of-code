package day04

import "fmt"

func (day *Day04) SolvePart1() error {
	var cost int
	bcp := NewBarcodePrinter()

	for _, barcode := range day.Input {
		bc := NewBarcode(barcode)
		bc.Analyze()

		// add instructions
		bcp.AddInstructions(bc.repairInst...)
		// get cost
		bCost := bcp.Cost()
		// print
		fmt.Printf("[%s] => [%s](%d)\n", bc.code, bcp.Print(len(bc.code)), bCost)

		cost += bCost
	}

	day.Answer = cost

	return nil
}

func (day *Day04) SolvePart2() error {
	return fmt.Errorf("Day #04 - Part 2 - Not implemented!")
}
