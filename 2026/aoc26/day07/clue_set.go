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
