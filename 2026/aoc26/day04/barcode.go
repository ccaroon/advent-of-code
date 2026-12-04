package day04

type Barcode string

type BarcodePrinter struct {
	instructions []rune
}

func NewBarcodePrinter() *BarcodePrinter {
	return &BarcodePrinter{}
}

func (printer *BarcodePrinter) ClearMemory() {
	printer.instructions = make([]rune, 0)
}

func (printer *BarcodePrinter) AddInstruction(inst rune) {
	printer.instructions = append(printer.instructions, inst)
}

func (printer *BarcodePrinter) Print(length int) Barcode {
	var bCode Barcode

	printer.ClearMemory()

	return bCode
}
