package day03

import (
	"fmt"
	"strings"

	"github.com/ernestosuarez/itertools"
)

type Position struct {
	row int
	col int
}

type TreePair struct {
	pos1 Position
	pos2 Position
}

type Forest struct {
	areaMap []string
	rows    int
	cols    int
}

const (
	tree   = '#'
	ground = '.'
)

func NewForest(areaMap []string) *Forest {
	return &Forest{
		areaMap: areaMap,
		rows:    len(areaMap),
		cols:    len(areaMap[0]),
	}
}

func (forest *Forest) InBounds(row, col int) bool {
	return row >= 0 && row < forest.rows && col >= 0 && col < forest.cols
}

func (forest *Forest) PrintAreaMap() {
	for _, row := range forest.areaMap {
		fmt.Println(row)
	}
}

func (forest *Forest) FindTreePair(rowId int, rowOfTrees string) []TreePair {
	var treePairs []TreePair
	var treeIndexes []int

	// find the index of all the trees in the row
	currIdx := 0
	for currIdx < len(rowOfTrees) {
		treeIdx := strings.IndexRune(rowOfTrees[currIdx:], tree)
		if treeIdx != -1 {
			currIdx += treeIdx + 1
			treeIndexes = append(treeIndexes, currIdx-1)
		} else {
			currIdx += 1
		}
	}

	// fmt.Println(treeIndexes)

	// If there are any trees in the row, then get all the combinations
	// of them and create one or more TreePairs to represent
	// the two trees in the "top" of a tree square
	if len(treeIndexes) > 0 {
		for pair := range itertools.CombinationsInt(treeIndexes, 2) {
			tPair := TreePair{
				pos1: Position{row: rowId, col: pair[0]},
				pos2: Position{row: rowId, col: pair[1]},
			}
			treePairs = append(treePairs, tPair)
		}
	}

	return treePairs
}

//    0 1 2 3 4
//    ---------
// 0 |. # . . .
// 1 |. . . . #
// 2 |. . . . .
// 3 |# . . . .
// 4 |. . . # .

// Trees at...
// 0,1 | 1,4 | 3,0 | 4,3
//

func (forest *Forest) CountTreeSquares() int {
	var count int = 0

	for rIdx, row := range forest.areaMap {
		tPairs := forest.FindTreePair(rIdx, row)

		for _, pair := range tPairs {
			left := pair.pos1
			right := pair.pos2
			distance := right.col - left.col

			// Look for tree in bottom/left at same distance
			blRowIdx := left.row + distance
			blColIdx := left.col
			hasBL := false
			if forest.InBounds(blRowIdx, blColIdx) {
				hasBL = forest.areaMap[blRowIdx][blColIdx] == tree
			}

			// Look for tree in bottom/right at same distance
			brRowIdx := right.row + distance
			brColIdx := right.col
			hasBR := false
			if forest.InBounds(brRowIdx, brColIdx) {
				hasBR = forest.areaMap[brRowIdx][brColIdx] == tree
			}

			if hasBR && hasBL {
				count += 1
			}
		}
	}

	return count
}
