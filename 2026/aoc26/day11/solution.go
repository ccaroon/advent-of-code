package day11

import (
	"fmt"
	"math"

	"github.com/dustin/go-humanize"
)

const targetItemNum = 2026

type findParams struct {
	uid         string
	startLocId  int
	endLocId    int
	hasEndLoc   bool
	targetNum   int
	incVal      int
	steadyCount int
	reportEvery int
	locIdCount  int
}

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

func findItemNumCount(ibn *IBN5100, params *findParams) int {
	var currLocId int = params.startLocId
	var locIdCount, currACC, prevACC, steadyCount int
	var keepLooking bool = true

	for keepLooking && steadyCount < params.steadyCount {
		ibn.SetACC(currLocId)
		ibn.Execute()

		prevACC = currACC
		currACC = ibn.ACC()
		if currACC == params.targetNum {
			locIdCount += 1
		}

		if currLocId%params.reportEvery == 0 {
			var endLoc string = "Infinity"
			if params.hasEndLoc {
				endLoc = fmt.Sprintf("%d", params.endLocId)
			}

			fmt.Printf(
				"[%s] => LocId: %d/%s | Steady: %d/%d | LocIdCount: %s\n",
				params.uid,
				currLocId,
				endLoc,
				steadyCount,
				params.steadyCount,
				humanize.Comma(int64(locIdCount)),
			)
		}

		if !params.hasEndLoc && math.Abs(float64(currACC)-float64(prevACC)) == 1 {
			steadyCount += 1

			var endLoc string = "Infinity"
			if params.hasEndLoc {
				endLoc = fmt.Sprintf("%d", params.endLocId)
			}

			fmt.Printf(
				"[%s] => LocId: %d/%s | Steady: %d/%d | LocIdCount: %s\n",
				params.uid,
				currLocId,
				endLoc,
				steadyCount,
				params.steadyCount,
				humanize.Comma(int64(locIdCount)),
			)
		} else {
			steadyCount = 0
		}

		currLocId += params.incVal

		if params.hasEndLoc && currLocId > params.endLocId {
			keepLooking = false
			// fmt.Printf("Ending At %d/%d\n", currLocId, params.endLocId)
		}
	}

	params.locIdCount = locIdCount

	fmt.Printf(
		"[%s] => END - LocId: %d | Steady: %d | LocIdCount: %s\n",
		params.uid,
		currLocId,
		steadyCount,
		humanize.Comma(int64(locIdCount)),
	)

	return locIdCount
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
// ---------------------------------------------------------------------------
// 2_038_122_420 - too low
// 4_024_704_774 - too low
// 6_062_827_194 - wrong!
// 4_076_244_840 - wrong!
// ---------------------------------------------------------------------------
func (day *Day11) SolvePart2() error {
	var ibn *IBN5100
	var instructions []*Instruction = make([]*Instruction, len(day.Input))
	var baseACC int
	var locIdCount int
	var fp findParams

	for idx, input := range day.Input {
		instructions[idx] = ParseInstruction(input)
	}

	ibn = NewIBN5100(0, instructions)
	ibn.Execute()
	baseACC = ibn.ACC()

	// negBoundary := targetItemNum - baseACC
	posBoundary := baseACC - targetItemNum

	// ---------------------------------------------------------------
	// From negBoundary to negInfinity or until 25 steady
	// LocIdCount => ?????
	// ---------------------------------------------------------------
	// fp = findParams{
	// 	uid:         "Stage #1/3",
	// 	startLocId:  negBoundary,
	// 	hasEndLoc:   false,
	// 	targetNum:   targetItemNum,
	// 	incVal:      -1,
	// 	reportEvery: 10_000_000,
	// 	steadyCount: 25,
	// }
	// locIdCount += findItemNumCount(ibn, fp)

	//             2_147_483_647
	//         1_056_934_053_974
	// 9_223_372_036_854_775_807

	// ---------------------------------------------------------------
	// From negBoundary+1 to posBoundary-1
	// LocIdCount => 51_540_066
	// ---------------------------------------------------------------
	// fp = findParams{
	// 	uid:         "Stage #2/3",
	// 	startLocId:  negBoundary + 1,
	// 	endLocId:    posBoundary - 1,
	// 	hasEndLoc:   true,
	// 	targetNum:   targetItemNum,
	// 	incVal:      1,
	// 	reportEvery: 10_000_000,
	// 	steadyCount: math.MaxInt64, // i.e. ignored
	// }
	// locIdCount += findItemNumCount(ibn, fp)

	// ---------------------------------------------------------------
	// From posBoundary to posInfinity or until 25 steady
	// LocIdCount => ?????
	// ---------------------------------------------------------------
	// fp = findParams{
	// 	uid:         "Stage #3/3",
	// 	startLocId:  posBoundary,
	// 	hasEndLoc:   false,
	// 	targetNum:   targetItemNum,
	// 	incVal:      1,
	// 	reportEvery: 10_000_000,
	// 	steadyCount: 25,
	// }
	// locIdCount += findItemNumCount(ibn, fp)

	// ---------------------------------------------------------------
	// TEST AREA
	// ---------------------------------------------------------------
	fp = findParams{
		uid:        "Test",
		startLocId: posBoundary + 1_500_000_000,
		// endLocId:    2130000000 + 1_000_000,
		// hasEndLoc:   true,
		targetNum:   targetItemNum,
		incVal:      1,
		reportEvery: 1_000_000,
		steadyCount: 500_000, //math.MaxInt64, // i.e. ignored
	}
	locIdCount += findItemNumCount(ibn, &fp)
	fmt.Printf("[%d] <=> [%d]\n", locIdCount, fp.locIdCount)
	// ---------------------------------------------------------------

	day.Answer = locIdCount

	return nil
}
