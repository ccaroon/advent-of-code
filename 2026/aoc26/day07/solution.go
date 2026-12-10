package day07

import "fmt"

func (day *Day07) SolvePart1() error {
	var numClues int = len(day.Input)
	var clueSet *ClueSet = NewClueSet(numClues)

	for _, clueSpec := range day.Input {
		clue := NewClueFromSpec(clueSpec)
		clueSet.AddClue(clue)
	}

	clueSet.Follow("SHOVEL")

	shovel := clueSet.LookupClue("SHOVEL")
	day.Answer = fmt.Sprintf("%d,%d", shovel.loc.x, shovel.loc.y)

	return nil
}

func (day *Day07) SolvePart2() error {
	var numClues int = len(day.Input)
	var clueSet *ClueSet = NewClueSet(numClues)

	for _, clueSpec := range day.Input {
		clue := NewClueFromSpec(clueSpec)
		clueSet.AddClue(clue)
	}

	fmt.Printf("Clue Input Count: [%d] | UniqueClues: [%d]\n", len(day.Input), len(clueSet.clues))

	// barrel := clueSet.FindX()
	// day.Answer = fmt.Sprintf("%d,%d", barrel.x, barrel.y)

	return fmt.Errorf("Day07 - Part 2 - NOT IMPLEMENTED ... in Progress!")
}
