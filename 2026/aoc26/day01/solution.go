package day01

func (day *Day01) SolvePart1() error {
	idList := NewIdList(day.Input)

	mcIds := idList.FindMostCommon(3)
	day.Answer = mcIds[0] * mcIds[1] * mcIds[2]

	return nil
}

func (day *Day01) SolvePart2() error {
	idList := NewIdList(day.Input)

	lcIds := idList.FindLeastCommon(3)
	day.Answer = lcIds[0] * lcIds[1] * lcIds[2]

	return nil
}
