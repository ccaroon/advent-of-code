package day05

import (
	"slices"
	"strconv"
	"strings"
)

func parseButtons(rawBtnInput string) []string {
	var btnIds []string

	btnDesc := strings.Split(rawBtnInput, " ")
	for _, btnId := range btnDesc {
		btnLen := len(btnId)
		btnIds = append(btnIds, btnId[1:btnLen-1])
	}

	return btnIds
}

func runStressTest(mw *Microwave, maxButtons int) int {
	var result int
	var uniqueValues []int

	for count := range maxButtons {
		values := mw.StressTest(count + 1)
		for _, val := range values {
			v, _ := strconv.Atoi(val)
			if !slices.Contains(uniqueValues, v) {
				uniqueValues = append(uniqueValues, v)
			}
		}
	}

	for _, val := range uniqueValues {
		result += val
	}

	return result
}

func (day *Day05) SolvePart1() error {
	btnIds := parseButtons(day.Input[0])
	microwave := NewMicrowave(btnIds)

	day.Answer = runStressTest(microwave, 3)

	return nil
}

func (day *Day05) SolvePart2() error {
	// var uniqueValues []int
	btnIds := parseButtons(day.Input[0])
	microwave := NewMicrowave(btnIds)

	// values := microwave.StressTest(len(btnIds))
	// for _, val := range values {
	// 	v, _ := strconv.Atoi(val)
	// 	if !slices.Contains(uniqueValues, v) {
	// 		uniqueValues = append(uniqueValues, v)
	// 	}
	// }
	// for _, val := range uniqueValues {
	// 	day.Answer += val
	// }

	day.Answer = runStressTest(microwave, len(btnIds))

	return nil
}
