package day06

import "fmt"

func (day *Day06) SolvePart1() error {
	var lightSet LightSet = LightSet{}

	// Read instructions; make connections
	for _, inst := range day.Input {
		lightSet.MakeConnections(inst)
	}

	cLight := lightSet.FindCenter()
	day.Answer = cLight.id

	return nil
}

func (day *Day06) SolvePart2() error {
	return fmt.Errorf("Day #06 - Part 2 - Not implemented!")
}
