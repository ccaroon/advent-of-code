package day09

import (
	"fmt"
	"strings"
)

type Mainboard struct {
	pcb       [][]*Trace
	rows      int
	cols      int
	printTime int
}

const (
	posCatTopEdge = iota
	posCatLeftEdge
	posCatBottomEdge
	posCatRightEdge
	posCatInnerTrace
)

func NewMainBoard(mbDesc []string) *Mainboard {
	var mBoard Mainboard = Mainboard{}

	mBoard.pcb = make([][]*Trace, len(mbDesc))
	for lIdx, line := range mbDesc {
		mBoard.pcb[lIdx] = make([]*Trace, len(line))

		for tIdx, symbol := range line {
			// fmt.Printf("[%c] -> [%v]\n", symbol, traceSet[symbol])
			mBoard.pcb[lIdx][tIdx] = traceSet[symbol]
		}
	}

	mBoard.rows = len(mBoard.pcb)
	mBoard.cols = len(mBoard.pcb[0])

	return &mBoard
}

func (mb *Mainboard) inBounds(pos Position) bool {
	row := pos.row
	col := pos.col
	return row >= 0 && row < mb.rows && col >= 0 && col < mb.cols
}

func (mb *Mainboard) positionCat(pos Position) int {
	var kind int

	switch {
	case mb.isEdge(pos, posCatTopEdge):
		kind = posCatTopEdge
	case mb.isEdge(pos, posCatBottomEdge):
		kind = posCatBottomEdge
	case mb.isEdge(pos, posCatLeftEdge):
		kind = posCatLeftEdge
	case mb.isEdge(pos, posCatRightEdge):
		kind = posCatRightEdge
	default:
		kind = posCatInnerTrace
	}

	return kind
}

func (mb *Mainboard) isEdge(pos Position, kind int) bool {
	var isEdge bool

	switch kind {
	case posCatTopEdge:
		isEdge = pos.row == 0
	case posCatBottomEdge:
		isEdge = pos.row == mb.rows-1
	case posCatLeftEdge:
		isEdge = pos.col == 0
	case posCatRightEdge:
		isEdge = pos.col == mb.cols-1
	}

	return isEdge
}

// Each corner **must** be a specific trace
func (mb *Mainboard) fixCorners() {
	// Fix the corners - Disregard if they are already correct
	// Top-Left => F
	mb.pcb[0][0] = traceSet[eff]

	// Top-Right => 7
	mb.pcb[0][mb.cols-1] = traceSet[svn]

	// Bottom-Left => L
	mb.pcb[mb.rows-1][0] = traceSet[ell]

	// Bottom-Right => J
	mb.pcb[mb.rows-1][mb.cols-1] = traceSet[jay]
}

func (mb *Mainboard) analyzeTrace(pos Position) *Nanobot {
	var bot Nanobot = Nanobot{
		id:     fmt.Sprintf("NB %s", pos.String()),
		target: mb.Peek(pos),
		trgPos: pos,
		posCat: mb.positionCat(pos),
	}

	abvTrace := mb.Peek(pos.Above())
	if abvTrace != nil && abvTrace.isDamaged() {
		bot.dmgLevel += 1
	}
	bot.abvTrace = abvTrace

	leftTrace := mb.Peek(pos.Left())
	if leftTrace != nil && leftTrace.isDamaged() {
		bot.dmgLevel += 1
	}
	bot.lftTrace = leftTrace

	belowTrace := mb.Peek(pos.Below())
	if belowTrace != nil && belowTrace.isDamaged() {
		bot.dmgLevel += 1
	}
	bot.blwTrace = belowTrace

	rightTrace := mb.Peek(pos.Right())
	if rightTrace != nil && rightTrace.isDamaged() {
		bot.dmgLevel += 1
	}
	bot.rhtTrace = rightTrace

	return &bot
}

func (mb *Mainboard) Peek(pos Position) *Trace {
	var trace *Trace
	if mb.inBounds(pos) {
		trace = mb.pcb[pos.row][pos.col]
	}

	return trace
}

func (mb *Mainboard) fixTraces() int {
	var numFixed int

	for row, line := range mb.pcb {
		for col, trace := range line {
			if trace.isDamaged() {
				repairBot := mb.analyzeTrace(Position{row, col})

				correctTrace := repairBot.Repair()
				if correctTrace != nil {
					numFixed += 1
					mb.pcb[row][col] = correctTrace
				}
			}
		}
	}

	return numFixed
}

func (mb *Mainboard) Repair() {
	var maxPasses int = 25
	var numTracesFixed int = 4

	mb.fixCorners()

	passes := 0
	for numTracesFixed > 0 && passes < maxPasses {
		// numTracesFixed = mb.fixBorder()
		numTracesFixed = mb.fixTraces()
		passes += 1
	}
}

//	   0 1 2 3 4
//	+-----------+
//
// 0 | 0 0 0 0 0
// 1 | 0 0 0 0 0
// 2 | 0 0 0 0 0
// 3 | 0 0 x 0 0
// 4 | 0 0 0 0 0
func (mb *Mainboard) CalcPrintTime() {
	for row, line := range mb.pcb {
		for col, trace := range line {
			if trace.Valid() {
				timeFactor := 1 + row + (col * 1000)

				// fmt.Printf("[%d,%d] => [%c] = [%d] (%d)\n", row, col, trace.symbol, timeFactor, trace.printTime*timeFactor)

				mb.printTime += trace.printTime * timeFactor
			}
		}
	}
}

func (mb *Mainboard) Print() {
	var rowOutput string

	for _, line := range mb.pcb {
		rowOutput = ""
		for _, trace := range line {
			rowOutput += trace.String() + " "
		}
		fmt.Println(strings.TrimSpace(rowOutput))
	}
}
