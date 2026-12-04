package day03

import "fmt"

func (day *Day03) SolvePart1() error {
	forest := NewForest(day.Input)
	// forest.PrintAreaMap()
	day.Answer = forest.CountTreeSquares()

	return nil
}

//    0 1 2 3 4
//    ---------
// 0 |. # . . .
// 1 |. . . . #
// 2 |. . . . .
// 3 |# . . . .
// 4 |. . . # .

// Trees at...
// 0,1 | 1,4 | 3,0 | 4,3
func (day *Day03) SolvePart2() error {

	pos1 := Position{0, 1}
	pos2 := Position{1, 4}
	pos3 := Position{3, 0}
	pos4 := Position{4, 3}

	// Top
	d := Distance(pos1, pos2)
	fmt.Printf("Top: %f\n", d)

	// Bottom
	d = Distance(pos3, pos4)
	fmt.Printf("Bottom: %f\n", d)

	// Left
	d = Distance(pos1, pos3)
	fmt.Printf("Left: %f\n", d)

	// Right
	d = Distance(pos2, pos4)
	fmt.Printf("Right: %f\n", d)

	return fmt.Errorf("Day #03 - Part 2 - Not implemented!")
}
