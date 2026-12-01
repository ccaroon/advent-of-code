package day01

import (
	"fmt"
)

func (day *Day01) SolvePart1() error {
	idList := NewIdList(day.Input)

	mcIds := idList.FindMostCommon(3)
	day.Answer = mcIds[0] * mcIds[1] * mcIds[2]

	return nil
}

func (day *Day01) SolvePart2() error {
	return fmt.Errorf("Not yet implemented!")
}
