package day05_test

import (
	"aoc26/day05"
	"aoc26/utils"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Day05", func() {

	DescribeTable("Buttons", func(btnId, startValue, expValue string) {
		button := day05.NewButton(btnId)

		result := button.Action(startValue)

		Expect(result).To(Equal(expValue))
	},

		Entry(nil, "9", "0", "9"),
		Entry(nil, "2", "42", "422"),

		Entry(nil, "*7", "0", "0"),
		Entry(nil, "*7", "7", "49"),

		Entry(nil, "/7", "0", "0"),
		Entry(nil, "/7", "118", "16"),

		Entry(nil, "1->8", "101", "808"),
		Entry(nil, "1->8", "247", "247"),
		Entry(nil, "1->8", "111", "888"),

		Entry(nil, "oct", "0", "0"),
		Entry(nil, "oct", "123", "173"),
		Entry(nil, "oct", "173", "255"),

		Entry(nil, "bksp", "0", "0"),
		Entry(nil, "bksp", "5", "0"),
		Entry(nil, "bksp", "173", "17"),
	)

	DescribeTable("Part1", func(inputFile string, expectedValue int) {
		input := utils.ReadInputFile(inputFile)
		day := day05.New(1, input)
		err := day.SolvePart1()

		Expect(err).To(BeNil())
		Expect(day.Answer).To(Equal(expectedValue))
	},

		Entry(nil, "data/part1/example1.data", 4268),
	)

	DescribeTable("Part2", func(inputFile string, expectedValue int) {
		input := utils.ReadInputFile(inputFile)
		day := day05.New(2, input)
		err := day.SolvePart2()

		Expect(err).To(BeNil())
		Expect(day.Answer).To(Equal(expectedValue))
	},

		Entry(nil, "data/part2/example1.data", 35332647),
	)
})
