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
	wayPoints = "roygbv"
)

func NewRobot(program string) *Robot {
	return &Robot{
		program:       program,
		currentPos:    0,
		totalDistance: 0,
	}
}

func (robot *Robot) ExecuteProgram() {
	for _, wp := range robot.program {
		robot.moveTo(wp)
	}
}

func (robot *Robot) moveTo(toWP rune) {
	var fromWP rune = rune(wayPoints[robot.currentPos%6])

	fromWPIdx := strings.IndexRune(wayPoints, fromWP)
	toWPIdx := strings.IndexRune(wayPoints, toWP)

	distance := toWPIdx - fromWPIdx
	// Check for "wrap"
	if distance <= 0 {
		distance += 6
	}

	// fmt.Printf("%c -> %c [%d]\n", fromWP, toWP, distance)

	robot.currentPos += distance
	robot.totalDistance += distance
}
