package day11

import (
	"fmt"
	"regexp"
	"strconv"
)

const ACC = "acc"

const (
	opAdd = iota
	opSub
)

const (
	condOpNone = iota
	condOpGT
	condOpLT
)

type Instruction struct {
	op        int
	operand1  string
	operand2  string
	condOp    int
	condValue int
}

// acc = 1538 - acc
// 1 -> acc|value
// 2 -> op
// 3 -> acc|value
var basicInstRE *regexp.Regexp = regexp.MustCompile(`^acc = (acc|-?\d+) (\+|-) (acc|-?\d+)$`)

// acc = acc + 48 if acc < 460
// 1 -> acc|value
// 2 -> op
// 3 -> acc|value
// 4 -> condOp
// 5 -> condValue
var condInstRE *regexp.Regexp = regexp.MustCompile(`^acc = (acc|-?\d+) (\+|-) (acc|-?\d+) if acc (<|>) (-?\d+)$`)

func NewInstruction(op, operand1, operand2 string, condOp string, condValue int) *Instruction {
	var inst Instruction = Instruction{
		operand1:  operand1,
		operand2:  operand2,
		condValue: condValue,
	}

	switch op {
	case "+":
		inst.op = opAdd
	case "-":
		inst.op = opSub
	default:
		panic(fmt.Sprintf("Invalid Operation: [%s]", op))
	}

	switch condOp {
	case "<":
		inst.condOp = condOpLT
	case ">":
		inst.condOp = condOpGT
	case "":
		inst.condOp = condOpNone
	default:
		panic(fmt.Sprintf("Invalid Conditional Operation: [%s]", condOp))
	}

	return &inst
}

func ParseInstruction(input string) *Instruction {
	var op, opr1, opr2, condOp string
	var condValue int

	matches := condInstRE.FindAllStringSubmatch(input, -1)
	if matches != nil {
		// op
		op = matches[0][2]

		// operand1
		opr1 = matches[0][1]
		opr2 = matches[0][3]

		// condOp
		condOp = matches[0][4]
		// condValue
		condValue, _ = strconv.Atoi(matches[0][5])
	}

	matches = basicInstRE.FindAllStringSubmatch(input, -1)
	if matches != nil {
		// op
		op = matches[0][2]

		// operand1
		opr1 = matches[0][1]
		opr2 = matches[0][3]

		// condOp - NOT a conditional operation
		condOp = ""
		// condValue
		condValue = 0
	}

	return NewInstruction(op, opr1, opr2, condOp, condValue)
}

func (inst *Instruction) Execute(acc int) int {
	var newAcc int
	var operand1, operand2 int
	var condIsTrue bool = true

	if inst.IsCond() {
		// if acc <op> <value>
		switch inst.condOp {
		case condOpLT:
			condIsTrue = acc < inst.condValue
		case condOpGT:
			condIsTrue = acc > inst.condValue
		}
	}

	if condIsTrue {
		// acc + 48
		// 1538 - acc
		if inst.operand1 == ACC {
			operand1 = acc
			operand2, _ = strconv.Atoi(inst.operand2)
		} else {
			operand1, _ = strconv.Atoi(inst.operand1)
			operand2 = acc
		}

		// acc = <acc|value> <op> <acc|value>
		switch inst.op {
		case opAdd:
			newAcc = operand1 + operand2
		case opSub:
			newAcc = operand1 - operand2
		}
	} else {
		// Instruction not execute, ACC value stays the same
		newAcc = acc
	}

	return newAcc
}

func (inst *Instruction) IsCond() bool {
	return inst.condOp != condOpNone
}
