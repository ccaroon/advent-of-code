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
		table.SeatGuests(arrangement)
		optimalHappy = max(optimalHappy, table.Happiness())
	}

	day.Answer = optimalHappy

	return nil
}

func (day *Day13) SolvePart2() error {
	var optimalHappy int = math.MinInt64
	var table Table = Table{}

	for _, ruleDesc := range day.Input {
		ParseRule(ruleDesc)
	}

	// Add rules for MySelf(tm)
	for name := range maps.Keys(guestList) {
		// Craig -> Other
		ParseRule(fmt.Sprintf("Craig would gain 0 happiness units by sitting next to %s.", name))
		// Other -> Craig
		ParseRule(fmt.Sprintf("%s would gain 0 happiness units by sitting next to Craig.", name))
	}

	guests := slices.Collect(maps.Values(guestList))
	for arrangement := range iterium.Permutations(guests, len(guests)) {
		table.SeatGuests(arrangement)
		optimalHappy = max(optimalHappy, table.Happiness())
	}

	day.Answer = optimalHappy

	return nil
}
