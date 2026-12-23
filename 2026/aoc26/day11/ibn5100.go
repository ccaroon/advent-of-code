package day11

type IBN5100 struct {
	acc          int
	instructions []*Instruction
}

func NewIBN5100(initialVal int, inst []*Instruction) *IBN5100 {
	return &IBN5100{
		acc:          initialVal,
		instructions: inst,
	}
}

func (ibn *IBN5100) SetACC(value int) {
	ibn.acc = value
}

func (ibn *IBN5100) ACC() int {
	return ibn.acc
}

func (ibn *IBN5100) Execute() {
	for _, inst := range ibn.instructions {
		ibn.acc = inst.Execute(ibn.acc)
		// fmt.Printf("%d) ACC = [%d]\n", idx, ibn.acc)
	}
}
