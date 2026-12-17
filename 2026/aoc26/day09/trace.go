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

func LookupTrace(symbol rune) *Trace {
	return traceSet[symbol]
}

func (t *Trace) isDamaged() bool {
	return t.symbol == dmg
}

func (t *Trace) isObstacle() bool {
	return t.symbol == obs
}

func (t *Trace) Valid() bool {
	return t.symbol != dmg && t.symbol != obs
}

func (t *Trace) IsA(symbol rune) bool {
	return t.symbol == symbol
}

func (t *Trace) String() string {
	return string(t.symbol)
}
