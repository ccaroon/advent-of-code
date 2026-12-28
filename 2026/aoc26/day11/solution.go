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

func findItemNumCount(ibn *IBN5100, params *findParams, count chan int) int {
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
				"[%s] => LocId: %d/%s (%d) | Stdy: %d/%d | Count: %s\n",
				params.uid,
				currLocId,
				endLoc,
				currACC,
				steadyCount,
				params.steadyCount,
				humanize.Comma(int64(locIdCount)),
			)
		}

		if !params.hasEndLoc && math.Abs(float64(currACC)-float64(prevACC)) == 1 {
			steadyCount += 1
		} else {
			// var endLoc string = "Infinity"
			// if params.hasEndLoc {
			// 	endLoc = fmt.Sprintf("%d", params.endLocId)
			// }

			// fmt.Printf("[%s] Resetti - LocId: %d/%s | Stdy: %d/%d\n", params.uid, currLocId, endLoc, steadyCount, params.steadyCount)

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
		"[%s] => END - LocId: %d | Stdy: %d | Count: %s\n",
		params.uid,
		currLocId,
		steadyCount,
		humanize.Comma(int64(locIdCount)),
	)

	count <- locIdCount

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
//
// [Stage #1/3] => LocId: -8840000000/Infinity | Stdy: 0/1000000 | Count: 8,291,294,361
// [Stage #3/3] => LocId: 8900000000/Infinity | Stdy: 0/1000000 | Count: 8,462,725,256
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

	for idx, input := range day.Input {
		instructions[idx] = ParseInstruction(input)
	}

	ibn = NewIBN5100(0, instructions)
	ibn.Execute()
	baseACC = ibn.ACC()

	negBoundary := targetItemNum - baseACC
	posBoundary := baseACC - targetItemNum

	fmt.Println(negBoundary, posBoundary)
	// ---------------------------------------------------------------
	// From negBoundary to negInfinity or until 25 steady
	// LocIdCount => ?????
	// ---------------------------------------------------------------
	s1Chan := make(chan int)
	s1Params := findParams{
		uid:         "Stage #1/3",
		startLocId:  negBoundary,
		hasEndLoc:   false,
		targetNum:   targetItemNum,
		incVal:      -1,
		reportEvery: 10_000_000,
		steadyCount: 100,
	}
	go findItemNumCount(ibn, &s1Params, s1Chan)

	//             2_147_483_647
	//         1_056_934_053_974
	// 9_223_372_036_854_775_807

	// ---------------------------------------------------------------
	// From negBoundary+1 to posBoundary-1
	// LocIdCount => 51_540_066
	// ---------------------------------------------------------------
	s2Chan := make(chan int)
	s2Params := findParams{
		uid:         "Stage #2/3",
		startLocId:  negBoundary + 1,
		endLocId:    posBoundary - 1,
		hasEndLoc:   true,
		targetNum:   targetItemNum,
		incVal:      1,
		reportEvery: 10_000_000,
		steadyCount: 1,
	}
	go findItemNumCount(ibn, &s2Params, s2Chan)

	// ---------------------------------------------------------------
	// From posBoundary to posInfinity or until 25 steady
	// LocIdCount => ?????
	// ---------------------------------------------------------------
	s3Chan := make(chan int)
	s3Params := findParams{
		uid:         "Stage #3/3",
		startLocId:  posBoundary,
		hasEndLoc:   false,
		targetNum:   targetItemNum,
		incVal:      1,
		reportEvery: 10_000_000,
		steadyCount: 100,
	}
	go findItemNumCount(ibn, &s3Params, s3Chan)

	s1Count := <-s1Chan
	s2Count := <-s2Chan
	s3Count := <-s3Chan
	fmt.Printf("Stage1 [%d] | Stage2 [%d] | Stage3 [%d]\n", s1Count, s2Count, s3Count)
	locIdCount = s1Count + s2Count + s3Count

	// ---------------------------------------------------------------
	// TEST AREA
	// ---------------------------------------------------------------
	// 2176000000
	// t1Params := findParams{
	// 	uid:        "Test #1",
	// 	startLocId: posBoundary + 2_000_000_000,
	// 	// endLocId:    2130000000 + 1_000_000,
	// 	// hasEndLoc:   true,
	// 	targetNum:   targetItemNum,
	// 	incVal:      1,
	// 	reportEvery: 1_000_000,
	// 	steadyCount: 99_000_000, //math.MaxInt64, // i.e. ignored
	// }
	// test1Chan := make(chan int)
	// go findItemNumCount(ibn, &t1Params, test1Chan)
	// ---------------------------------------------------------------
	// t2Params := findParams{
	// 	uid:         "Test #2",
	// 	startLocId:  0,
	// 	endLocId:    2_000_000_000,
	// 	hasEndLoc:   true,
	// 	targetNum:   targetItemNum,
	// 	incVal:      1,
	// 	reportEvery: 10_000_000,
	// 	steadyCount: 10,
	// }
	// test2Chan := make(chan int)
	// go findItemNumCount(ibn, &t2Params, test2Chan)
	// ---------------------------------------------------------------
	// locIdCount += <-test1Chan
	// locIdCount += <-test2Chan

	day.Answer = locIdCount

	return nil
}
