package day02

func (day *Day02) SolvePart1() error {
	var robot = NewRobot(day.Input[0])

	robot.ExecuteProgram()

	day.Answer = robot.totalDistance

	return nil
}

func (day *Day02) SolvePart2() error {
	var robot = NewRobot(day.Input[0])

	robot.RecompileHack()
	robot.ExecuteProgram()

	day.Answer = robot.totalDistance

	return nil
}
