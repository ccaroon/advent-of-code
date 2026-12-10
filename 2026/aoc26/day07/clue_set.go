package day07

import "fmt"

type ClueSet struct {
	clues map[string]*Clue
}

func NewClueSet(size int) *ClueSet {
	return &ClueSet{
		clues: make(map[string]*Clue, size),
	}
}

func (cs *ClueSet) LookupClue(name string) *Clue {
	return cs.clues[name]
}

func (cs *ClueSet) AddClue(clue *Clue) {
	cs.clues[clue.name] = clue
}

func (cs *ClueSet) Follow(startClueName string) {
	var startClue *Clue = cs.LookupClue(startClueName)

	if startClue != nil {
		startClue.Resolve(cs)
	} else {
		panic(
			fmt.Sprintf("ERR: Starting Clue Not Found: [%s]", startClueName),
		)
	}
}

// X is only ref'd on line 129 of the input.data (clues)
// There are only 590 unique clues out of 790 in the clues list
// i.e. the LEFT side of the clue is NOT always unique
// Example: WNBTKP
func (cs *ClueSet) FindX() Location {
	var xLoc Location

	return xLoc
}
