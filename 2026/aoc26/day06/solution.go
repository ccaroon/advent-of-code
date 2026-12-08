package day06

import "fmt"

func (day *Day06) SolvePart1() error {
	var lightSet LightSet = LightSet{}
	var instructions = day.Input

	for _, inst := range instructions {
		// fmt.Printf("+ %s\n", inst)
		lightSet.MakeConnections(inst)
	}

	fmt.Printf("Num Lights: [%d]\n", lightSet.Count())
	fmt.Printf("CenterIdx: %d\n", lightSet.CenterIndex())

	midLight := lightSet.WalkEdge(
		lightSet.FindCorner(),
		lightSet.CenterIndex(),
	)
	fmt.Println(midLight.id)
	// lightSet.CountConnections()

	day.Answer = lightSet.FindCenter()

	return nil
}

func (day *Day06) SolvePart2() error {
	return fmt.Errorf("Day #06 - Part 2 - Not implemented!")
}
