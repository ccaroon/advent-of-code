package day11

func (day *Day11) SolvePart1() error {
	var ibn *IBN5100
	var instructions []*Instruction = make([]*Instruction, len(day.Input))

	for idx, input := range day.Input {
		instructions[idx] = ParseInstruction(input)
	}

	ibn = NewIBN5100(2026, instructions)
	ibn.Execute()

	day.Answer = ibn.ACC()

	return nil
}

// 412, 415, 416, 421, 422, 423, 424, 429, 430, 433, 438, 441, 442, 447,
// 448, 449, 450, 455, 456, 459, 460, 463, 464, 469, 470, 471, 472, 477,
// 478, 481, 486, 489, 490, 495, 496, 497, 498, 503, 504, 507
func (day *Day11) SolvePart2() error {
	var ibn *IBN5100
	var instructions []*Instruction = make([]*Instruction, len(day.Input))

	for idx, input := range day.Input {
		instructions[idx] = ParseInstruction(input)
	}

	ibn = NewIBN5100(412, instructions)
	ibn.Execute()

	day.Answer = ibn.ACC()

	return nil
}
