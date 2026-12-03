package day02

import (
	"strings"
)

type Robot struct {
	program       string
	currentPos    int
	totalDistance int
}

const (
	wayPoints     = "roygbv"
	wayPointCount = len(wayPoints)
)

func NewRobot(program string) *Robot {
	return &Robot{
		program:       program,
		currentPos:    0,
		totalDistance: 0,
	}
}

// Re-write/re-compile the program to force the robot to travel the
// farthest distance possible each move
func (robot *Robot) RecompileHack() {
	var newProgram string

	// vrvbvg -> rvvvbg
	// ----------------
	// Since the robot always starts on "r"...
	// find all "r"s, remove & add to newProgram
	for strings.ContainsRune(robot.program, 'r') {
		newProgram += "r"
		before, after, _ := strings.Cut(robot.program, "r")
		robot.program = before + after
	}

	// find all other waypoints in reverse order, remove & add to newProgram
	// ...excluding "r" which has already been dealt with.
	for idx := wayPointCount - 1; idx >= 1; idx-- {
		targetWP := wayPoints[idx]
		for strings.ContainsRune(robot.program, rune(targetWP)) {
			newProgram += string(targetWP)
			before, after, _ := strings.Cut(robot.program, string(targetWP))
			robot.program = before + after
		}
	}

	// fmt.Printf("=> ReCompile [%s] -> [%s]\n", robot.program, newProgram)

	robot.program = newProgram
}

func (robot *Robot) ExecuteProgram() {
	for _, wp := range robot.program {
		robot.moveTo(wp)
	}
}

func (robot *Robot) FindDistance(toWP rune) int {
	var fromWP rune = rune(wayPoints[robot.currentPos%wayPointCount])

	fromWPIdx := strings.IndexRune(wayPoints, fromWP)
	toWPIdx := strings.IndexRune(wayPoints, toWP)

	distance := toWPIdx - fromWPIdx
	// Check for "wrap"
	if distance <= 0 {
		distance += wayPointCount
	}
	// fmt.Printf("%c -> %c [%d]\n", fromWP, toWP, distance)

	return distance
}

func (robot *Robot) moveTo(toWP rune) {
	distance := robot.FindDistance(toWP)

	robot.currentPos += distance
	robot.totalDistance += distance
}
