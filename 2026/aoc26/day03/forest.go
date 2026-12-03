package day03

import (
	"fmt"
	"strings"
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

func (forest *Forest) FindTreePair(lineOfTrees string) {

}

// Example
// ----------
// #...#
// .....
// ..#.#
// .....
// #.#.#
// ----------
// #.#.#
// .....
// #.#.#
// .....
// #.#.#
// ----------
func (forest *Forest) CountTreeSquares() int {
	var count int

	for rIdx, row := range forest.areaMap {
		for cIdx, thing := range row {
			// TODO: Need to find **ALL** the tree pair on each row
			// ...not just the first
			if thing == tree {
				// find next tree and distance to it
				nextTreeIdx := strings.IndexRune(row[cIdx+1:], tree)
				if nextTreeIdx != -1 {
					nextTreeIdx += cIdx + 1

					distance := nextTreeIdx - cIdx
					// fmt.Printf("Found Trees @ [%d]...[%d] d(%d)\n", cIdx, nextTreeIdx, distance)

					// Look for tree in bottom/right at same distance
					brRowIdx := rIdx + distance
					brColIdx := cIdx
					hasBR := false
					if forest.InBounds(brRowIdx, brColIdx) {
						hasBR = forest.areaMap[brRowIdx][brColIdx] == tree
					}

					// Look for tree in bottom/left at same distance
					blRowIdx := rIdx
					blColIdx := cIdx + distance
					hasBL := false
					if forest.InBounds(blRowIdx, blColIdx) {
						hasBL = forest.areaMap[blRowIdx][blColIdx] == tree
					}

					if hasBR && hasBL {
						count += 1
					}
				}
			}
		}
	}

	// find a tree '#'
	// walk forward to find a tree in same row; count distance between

	// walk down to find a tree in same column, same distance away
	// Don't actually need to walk, just check row,col for a tree

	// walk backward to find a tree in same row, same distance away
	// Don't actually need to walk, just check row,col for a tree

	// if success == count += 1 square

	// find next tree '#', repeat

	return count
}
