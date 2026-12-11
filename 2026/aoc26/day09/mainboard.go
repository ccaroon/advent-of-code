package day09

type Trace struct {
	symbol    rune
	printTime int
}

const (
	dmg = '.'
	obs = '#'
	vrt = '|'
	hrz = '-'
	eff = 'F'
	svn = '7'
	ell = 'L'
	jay = 'J'
)

var traceSet map[rune]*Trace = map[rune]*Trace{
	dmg: &Trace{dmg, 0},
	obs: &Trace{obs, 0},
	vrt: &Trace{vrt, 2},
	hrz: &Trace{hrz, 3},
	eff: &Trace{eff, 5},
	svn: &Trace{svn, 7},
	ell: &Trace{ell, 11},
	jay: &Trace{jay, 13},
}

func (t *Trace) Valid() bool {
	return t.symbol != dmg && t.symbol != obs
}

type Mainboard struct {
	pcb       [][]*Trace
	printTime int
}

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

	return &mBoard
}

func (mb *Mainboard) Repair() {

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
