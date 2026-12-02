package day02

import "fmt"

func (day *Day02) SolvePart1() error {
	var robot = NewRobot(day.Input[0])

	robot.ExecuteProgram()

	day.Answer = robot.totalDistance

	return nil
}

func (day *Day02) SolvePart2() error {
	return fmt.Errorf("Day #02 - Part 2 - Not implemented!")
}
