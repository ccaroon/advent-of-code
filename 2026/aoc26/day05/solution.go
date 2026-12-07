package day05

import (
	"fmt"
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
	btnIds := parseButtons(day.Input[0])

	microwave := NewMicrowave(btnIds)

	// singleValue := microwave.StressTest(1)
	// fmt.Println(singleValue)

	doubleValue := microwave.StressTest(2)
	fmt.Println(doubleValue)

	// tripleValue := microwave.StressTest(3)
	// fmt.Println(tripleValue)

	// microwave.pressButton("9")
	// fmt.Printf("Display [%s]\n", microwave.DisplayValue)

	return nil
}

func (day *Day05) SolvePart2() error {
	return fmt.Errorf("Day #05 - Part 2 - Not implemented!")
}
