package day13

import "fmt"

func (day *Day13) SolvePart1() error {
	for _, ruleDesc := range day.Input {
		ParseRule(ruleDesc)
	}

	p := GetPerson("Alice")
	fmt.Println(p)

	return nil
}

func (day *Day13) SolvePart2() error {
	return fmt.Errorf("Day #13 - Part 2 - Not implemented!")
}
