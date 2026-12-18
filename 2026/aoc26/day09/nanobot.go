package day09

import "slices"

type Nanobot struct {
	id       string
	target   *Trace
	trgPos   Position
	posCat   int // position category: top,left,bottom,right edge or inner
	dmgLevel int // number of damaged traces surrounding
	abvTrace *Trace
	lftTrace *Trace
	blwTrace *Trace
	rhtTrace *Trace
}

func (nb *Nanobot) countObstacles() int {
	var obsCount int

	if nb.abvTrace != nil && nb.abvTrace.isObstacle() {
		obsCount += 1
	}

	if nb.lftTrace != nil && nb.lftTrace.isObstacle() {
		obsCount += 1
	}

	if nb.blwTrace != nil && nb.blwTrace.isObstacle() {
		obsCount += 1
	}

	if nb.rhtTrace != nil && nb.rhtTrace.isObstacle() {
		obsCount += 1
	}

	return obsCount
}

func (nb *Nanobot) Repair() *Trace {
	var correctTrace *Trace

	// . . . # . .
	// . . . . . .
	// F . . . F .
	// L . . 7 . .
	// . . . . . .
	// . . . # . .

	//
	options := []rune{vrt, hrz, eff, svn, ell, jay}
	toRemove := make([]rune, 0)

	// remove invalid options based on trace position
	if nb.posCat == posCatTopEdge {
		// remove: vrt, ell, jay
		toRemove = append(toRemove, vrt, ell, jay)
		// _ = slices.Index(options, vrt)
		// options = slices.DeleteFunc(options, func(sym rune) bool {
		// 	return sym == vrt || sym == ell || sym == jay
		// })
	} else if nb.posCat == posCatBottomEdge {
		// remove: vrt, eff, svn
		toRemove = append(toRemove, vrt, eff, svn)
		// options = slices.DeleteFunc(options, func(sym rune) bool {
		// 	return sym == vrt || sym == eff || sym == svn
		// })
	} else if nb.posCat == posCatLeftEdge {
		// remove: hrz, svn, jay
		toRemove = append(toRemove, hrz, svn, jay)
		// options = slices.DeleteFunc(options, func(sym rune) bool {
		// 	return sym == hrz || sym == svn || sym == jay
		// })
	} else if nb.posCat == posCatRightEdge {
		// remove: hrz, eff, ell
		toRemove = append(toRemove, hrz, eff, ell)
		// options = slices.DeleteFunc(options, func(sym rune) bool {
		// 	return sym == hrz || sym == svn || sym == jay
		// })
	}

	options = slices.DeleteFunc(options, func(sym rune) bool {
		return slices.Contains(toRemove, sym)
	})

	// // Check for Obstacles
	// obsCount := nb.countObstacles()
	// if obsCount >= 3 {
	// 	// No options; can't repair
	// 	options = make([]rune, 0)
	// } else {
	// 	// if nb.abvTrace.isObstacle() {
	// 	// 	// remove: vrt, ell, jay
	// 	// }
	// }

	if len(options) == 1 {
		correctTrace = LookupTrace(options[0])
	}

	return correctTrace
}
