package day13

import (
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/mowshon/iterium/v2"
)

func (day *Day13) SolvePart1() error {
	var optimalHappy int = math.MinInt64
	var table Table = Table{}

	for _, ruleDesc := range day.Input {
		ParseRule(ruleDesc)
	}

	guests := slices.Collect(maps.Values(guestList))
	for arrangement := range iterium.Permutations(guests, len(guests)) {
		// fmt.Println(arrangement)
		table.SeatGuests(arrangement)
		optimalHappy = max(optimalHappy, table.Happiness())
	}

	// guests := []*Person{
	// 	GetPerson("Alice"),
	// 	GetPerson("Bob"),
	// 	GetPerson("Carol"),
	// 	GetPerson("David"),
	// }
	// table.SeatGuests(guests)

	day.Answer = optimalHappy

	return nil
}

func (day *Day13) SolvePart2() error {
	return fmt.Errorf("Day #13 - Part 2 - Not implemented!")
}
