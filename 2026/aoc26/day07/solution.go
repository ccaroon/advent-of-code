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

	// clue := clueSet.LookupClue("CRAIG")
	// if clue != nil {
	// 	fmt.Println("Found it")
	// } else {
	// 	fmt.Println("CRAIG is NIL")
	// 	fmt.Println(clue)
	// }

	clueSet.Follow("X")

	barrel := clueSet.LookupClue("X")
	day.Answer = fmt.Sprintf("%d,%d", barrel.loc.x, barrel.loc.y)

	return nil
}
