package day05

import (
	"fmt"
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

func (day *Day05) SolvePart1() error {
	var uniqueValues []int
	btnIds := parseButtons(day.Input[0])

	microwave := NewMicrowave(btnIds)

	singleValues := microwave.StressTest(1)
	// fmt.Println(singleValues)
	for _, val := range singleValues {
		v, _ := strconv.Atoi(val)
		if !slices.Contains(uniqueValues, v) {
			uniqueValues = append(uniqueValues, v)
		}
	}

	doubleValues := microwave.StressTest(2)
	// fmt.Println(doubleValues)
	for _, val := range doubleValues {
		v, _ := strconv.Atoi(val)
		if !slices.Contains(uniqueValues, v) {
			uniqueValues = append(uniqueValues, v)
		}
	}

	tripleValues := microwave.StressTest(3)
	// fmt.Println(tripleValues)
	for _, val := range tripleValues {
		v, _ := strconv.Atoi(val)
		if !slices.Contains(uniqueValues, v) {
			uniqueValues = append(uniqueValues, v)
		}
	}

	for _, val := range uniqueValues {
		day.Answer += val
	}

	return nil
}

func (day *Day05) SolvePart2() error {
	return fmt.Errorf("Day #05 - Part 2 - Not implemented!")
}
