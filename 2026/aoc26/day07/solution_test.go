package day07_test

import (
	"aoc26/day07"
	"aoc26/utils"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Day07", func() {

	DescribeTable("Part1", func(inputFile string, expectedValue string) {
		input := utils.ReadInputFile(inputFile)
		day := day07.New(1, input)
		err := day.SolvePart1()

		Expect(err).To(BeNil())
		Expect(day.Answer).To(Equal(expectedValue))
	},

		Entry(nil, "data/part1/example1.data", "10185,13797"),
	)

	DescribeTable("Part2", func(inputFile string, expectedValue string) {
		input := utils.ReadInputFile(inputFile)
		day := day07.New(2, input)
		err := day.SolvePart2()

		Expect(err).To(BeNil())
		Expect(day.Answer).To(Equal(expectedValue))
	},

		Entry(nil, "data/part2/example1.data", "10492,13797"),
	)
})
