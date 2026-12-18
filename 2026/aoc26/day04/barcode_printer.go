package day04

type BarcodePrinter struct {
	instructions []rune
}

func NewBarcodePrinter() *BarcodePrinter {
	var bcp BarcodePrinter = BarcodePrinter{}
	bcp.ClearMemory()

	return &bcp
}

func (bcp *BarcodePrinter) ClearMemory() {
	bcp.instructions = make([]rune, 0)
}

func (bcp *BarcodePrinter) AddInstructions(inst ...rune) {
	bcp.instructions = append(bcp.instructions, inst...)
}

func (bcp *BarcodePrinter) Cost() int {
	return len(bcp.instructions)
}

func (bcp *BarcodePrinter) Print(length int) string {
	var bCode string

	for range length {
		for _, inst := range bcp.instructions {
			bCode += string(inst)
		}
	}

	bcp.ClearMemory()

	return bCode
}
