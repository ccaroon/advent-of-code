package day02_test

import (
	"aoc26/day02"
	"aoc26/utils"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Day02", func() {

	DescribeTable("Part1", func(inputFile string, expectedValue int) {
		input := utils.ReadInputFile(inputFile)
		day := day02.New(1, input)
		err := day.SolvePart1()

		Expect(err).To(BeNil())
		Expect(day.Answer).To(Equal(expectedValue))
	},

		Entry(nil, "data/part1/example1.data", 11),
		Entry(nil, "data/part1/example2.data", 30),
		Entry(nil, "data/part1/example3.data", 35),
		Entry(nil, "data/part1/example4.data", 16),
		Entry(nil, "data/part1/example5.data", 16),
	)

	DescribeTable("Part2", func(inputFile string, expectedValue int) {
		input := utils.ReadInputFile(inputFile)
		day := day02.New(2, input)
		err := day.SolvePart2()

		Expect(err).To(BeNil())
		Expect(day.Answer).To(Equal(expectedValue))
	},

		Entry(nil, "data/part2/example1.data", 32),
		Entry(nil, "data/part2/example2.data", 33),
		Entry(nil, "data/part2/example3.data", 55),
		Entry(nil, "data/part2/example4.data", 103),
	)
})
