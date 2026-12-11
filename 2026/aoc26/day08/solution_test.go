package day08_test

import (
	"aoc26/day08"
	"aoc26/utils"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Day08", func() {

	DescribeTable("Part1", func(inputFile string, expectedValue string) {
		input := utils.ReadInputFile(inputFile)
		day := day08.New(1, input)
		err := day.SolvePart1()

		Expect(err).To(BeNil())
		Expect(day.Answer).To(Equal(expectedValue))
	},

		Entry(nil, "data/part1/example1.data", "dceacbed"),
	)

	DescribeTable("Part2", func(inputFile string, expectedValue string) {
		input := utils.ReadInputFile(inputFile)
		day := day08.New(2, input)
		err := day.SolvePart2()

		Expect(err).To(BeNil())
		Expect(day.Answer).To(Equal(expectedValue))
	},

		Entry(nil, "data/part2/example1.data", "edebcaac"),
	)
})
