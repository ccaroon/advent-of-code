package day09_test

import (
	"aoc26/day09"
	"aoc26/utils"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Day09", func() {

	DescribeTable("Part1", func(inputFile string, expectedValue int) {
		input := utils.ReadInputFile(inputFile)
		day := day09.New(1, input)
		err := day.SolvePart1()

		Expect(err).To(BeNil())
		Expect(day.Answer).To(Equal(expectedValue))
	},
		// Entry(nil, "data/part1/example0-0.data", 290521),
		// Entry(nil, "data/part1/example0-1.data", 50104),
		// Entry(nil, "data/part1/example0-2.data", 1853455),
		Entry(nil, "data/part1/example1.data", 290521),
		// Entry(nil, "data/part1/example2.data", 1853455),
	)

	DescribeTable("Part2", func(inputFile string, expectedValue int) {
		input := utils.ReadInputFile(inputFile)
		day := day09.New(2, input)
		err := day.SolvePart2()

		Expect(err).To(BeNil())
		Expect(day.Answer).To(Equal(expectedValue))
	},

		Entry(nil, "data/part2/example1.data", 0),
	)
})
