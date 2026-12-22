package day04

import (
	"strings"
)

const (
	Red       = 'r'
	Orange    = 'o'
	Yellow    = 'y'
	Green     = 'g'
	Blue      = 'b'
	Violet    = 'v'
	Illegible = '?'
)

type Barcode struct {
	code           string
	length         int
	uniqueColors   []rune
	redCount       int
	orangeCount    int
	yellowCount    int
	greenCount     int
	blueCount      int
	violetCount    int
	illegibleCount int
	uniqueCount    int
	repairInst     []rune
}

func NewBarcode(code string) *Barcode {
	var bc Barcode = Barcode{
		code:         code,
		length:       len(code),
		uniqueColors: make([]rune, 0),
		repairInst:   make([]rune, 0),
	}

	bc.redCount = strings.Count(code, string(Red))
	if bc.redCount > 0 {
		bc.uniqueColors = append(bc.uniqueColors, Red)
	}

	bc.orangeCount = strings.Count(code, string(Orange))
	if bc.orangeCount > 0 {
		bc.uniqueColors = append(bc.uniqueColors, Orange)
	}

	bc.yellowCount = strings.Count(code, string(Yellow))
	if bc.yellowCount > 0 {
		bc.uniqueColors = append(bc.uniqueColors, Yellow)
	}

	bc.greenCount = strings.Count(code, string(Green))
	if bc.greenCount > 0 {
		bc.uniqueColors = append(bc.uniqueColors, Green)
	}

	bc.blueCount = strings.Count(code, string(Blue))
	if bc.blueCount > 0 {
		bc.uniqueColors = append(bc.uniqueColors, Blue)
	}

	bc.violetCount = strings.Count(code, string(Violet))
	if bc.violetCount > 0 {
		bc.uniqueColors = append(bc.uniqueColors, Violet)
	}

	bc.uniqueCount = len(bc.uniqueColors)
	bc.illegibleCount = strings.Count(code, string(Illegible))

	return &bc
}

func findPattern(input string) string {
	var repeat string

	for checkLen := range len(input) {
		prefix := input[0 : checkLen+1]
		if strings.HasPrefix(input[checkLen+1:], prefix) {
			// found a repeating string
			repCount := len(input) / len(prefix)
			tryPattern := strings.Repeat(prefix, repCount)
			if strings.HasPrefix(input, tryPattern) {
				repeat = prefix
				break
			}
		}
	}

	return repeat
}

func buildPattern(input string) string {
	// ?rv => vr

	// o??v???y => ovyvo

	// ??bg?v?? => bvbg
	// TODO: YOU ARE HERE

	return "TODO"
}

// Analyze the damaged barcode
// Updates the list of printer instructions to repair it
func (bc *Barcode) Analyze() {
	if bc.illegibleCount == 0 {
		// no ? - all colors
		// Ex: rgbrgbrgbr
		// rgbrgbrgbr -> rgb
		pattern := findPattern(bc.code)
		bc.repairInst = []rune(pattern)
	} else if bc.uniqueCount == 0 {
		// all ? - no colors
		// Ex: ???
		// choose any single instruction
		bc.repairInst = append(bc.repairInst, Red)
	} else if bc.uniqueCount == 1 {
		// all ?, except 1 other color
		// Ex: ??b?????
		bc.repairInst = append(bc.repairInst, bc.uniqueColors[0])
	} else {
		// mix of colors and ?
		// Ex: ?rv
		// TODO: this
		pattern := buildPattern(bc.code)
		bc.repairInst = []rune(pattern)
	}
}

func (bc *Barcode) String() string {
	return bc.code
}
