package day06

import (
	"fmt"
	"strconv"
)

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
	var lightSet LightSet = LightSet{}

	l2026 := lightSet.GetLight(2026)
	coord := lightSet.FindCoord(l2026)

	answerStr := fmt.Sprintf("%d0%d", coord.row, coord.col)

	day.Answer, _ = strconv.Atoi(answerStr)

	return nil
}
