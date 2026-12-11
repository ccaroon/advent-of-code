package day08

import (
	"fmt"
	"strconv"
	"strings"
)

func parseInput(input []string) *PGParams {
	var params PGParams = PGParams{}

	// Seed
	seedData := strings.SplitN(input[0], ":", 2)
	params.seed = strings.TrimSpace(seedData[1])

	// Start
	startData := strings.SplitN(input[1], ":", 2)
	params.start, _ = strconv.Atoi(
		strings.TrimSpace(startData[1]),
	)

	// Length
	lengthData := strings.SplitN(input[2], ":", 2)
	params.length, _ = strconv.Atoi(
		strings.TrimSpace(lengthData[1]),
	)

	return &params
}

func (day *Day08) SolvePart1() error {
	pgParams := parseInput(day.Input)

	day.Answer = GeneratePassword(pgParams)

	return nil
}

func (day *Day08) SolvePart2() error {
	return fmt.Errorf("Day #08 - Part 2 - Not implemented!")
}
