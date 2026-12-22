package day11

import "fmt"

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

func (day *Day11) SolvePart2() error {
	return fmt.Errorf("Day #11 - Part 2 - Not implemented!")
}
