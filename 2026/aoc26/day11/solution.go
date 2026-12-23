package day11

import (
	"fmt"
	"math"
)

const targetItemNum = 2026

func (day *Day11) SolvePart1() error {
	var ibn *IBN5100
	var instructions []*Instruction = make([]*Instruction, len(day.Input))

	for idx, input := range day.Input {
		instructions[idx] = ParseInstruction(input)
	}

	ibn = NewIBN5100(targetItemNum, instructions)
	ibn.Execute()

	day.Answer = ibn.ACC()

	return nil
}

// 412, 415, 416, 421, 422, 423, 424, 429, 430, 433, 438, 441, 442, 447,
// 448, 449, 450, 455, 456, 459, 460, 463, 464, 469, 470, 471, 472, 477,
// 478, 481, 486, 489, 490, 495, 496, 497, 498, 503, 504, 507
// ------------
// Get the value of ACC = 0
// Calc how many lIds to 2026
//   - 0 -> 2438 - 2026 => 412
//
// Inc until it stops "bouncing around" the target number of 2026
// and starts increasing at a steady rate (+1) again, i.e. diff = 1
func (day *Day11) SolvePart2() error {
	var ibn *IBN5100
	var instructions []*Instruction = make([]*Instruction, len(day.Input))
	var locIdCount int

	for idx, input := range day.Input {
		instructions[idx] = ParseInstruction(input)
	}

	// -------------------------------------------------------------
	// lId := 0
	// lId := targetItemNum - 144237876
	// lId := 144237876 - targetItemNum
	// lId := -144235850
	// lId := math.MinInt64
	// lId := -200000000
	// ibn = NewIBN5100(lId, instructions)
	// ibn.Execute()
	// fmt.Printf("LocId[%d] => ACC[%d]\n", lId, ibn.ACC())
	// -------------------------------------------------------------
	// ibn = NewIBN5100(0, instructions)
	// ibn.Execute()
	// startId := targetItemNum - ibn.ACC()
	// // startId := ibn.ACC() - targetItemNum
	// fmt.Printf("Start LocId [%d]\n", startId)
	// incVal := 1
	// if startId < 0 {
	// 	incVal = -1
	// }
	// for locId := startId; locId > startId+(25*incVal); locId += incVal {
	// 	ibn.SetACC(locId)
	// 	ibn.Execute()
	// 	fmt.Printf("%d => %d\n", locId, ibn.ACC())
	// }
	// -------------------------------------------------------------

	// -------------------------------------------------------------
	// 2_038_122_420 - too low
	// -------------------------------------------------------------
	ibn = NewIBN5100(0, instructions)
	ibn.Execute()
	accZero := ibn.ACC()

	ibn.SetACC(1)
	ibn.Execute()
	accOne := ibn.ACC()

	var startLocId int
	var incValue int
	if accOne > accZero {
		// Increasing
		startLocId = targetItemNum - accZero
		incValue = -1
	} else if accOne < accZero {
		// Decreasing
		startLocId = accZero - targetItemNum
		incValue = 1
	}
	fmt.Printf("Start LocId [%d]\n", startLocId)

	var currLocId int = startLocId
	var currACC, prevACC, steadyCount int
	var keepLooking bool = true
	for keepLooking && steadyCount < 25 {
		ibn.SetACC(currLocId)
		ibn.Execute()

		prevACC = currACC
		currACC = ibn.ACC()
		if currACC == targetItemNum {
			locIdCount += 1
			if locIdCount%10_000_000 == 0 {
				fmt.Printf("LocIdCount: %d\n", locIdCount)
			}
		}

		// fmt.Printf("l[%d] => p[%d] - c[%d]\n", currLocId, prevACC, currACC)

		if math.Abs(float64(currACC)-float64(prevACC)) == 1 {
			steadyCount += 1
			// fmt.Printf("[%d] - [%d] => %d\n", currACC, prevACC, steadyCount)
		} else {
			steadyCount = 0
			// steadyCount += 1
		}

		currLocId += incValue
	}

	day.Answer = locIdCount
	// -------------------------------------------------------------

	return nil
}
