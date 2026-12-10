package day07

import (
	"fmt"
	"regexp"
	"strconv"
)

const (
	specTypeExact = iota
	specTypeOffset
	specTypeBetween
)

var (
	exactRE   = regexp.MustCompile(`(\w+) is at (\d+),(\d+)`)
	offsetRE  = regexp.MustCompile(`(\w+) is (\+|-)(\d+),(\+|-)(\d+) from (\w+)`)
	betweenRE = regexp.MustCompile(`(\w+) is between (\w+) and (\w+)`)
)

type Clue struct {
	name     string
	specType int
	loc      Location
	refClue1 *Clue
	refClue2 *Clue
	resolved bool
}

func NewClueFromSpec(spec string) *Clue {
	var clue Clue = Clue{}

	switch {
	case exactRE.MatchString(spec):
		// specTypeExact
		clue.specType = specTypeExact

		matches := exactRE.FindStringSubmatch(spec)
		clue.name = matches[1]
		clue.loc.x, _ = strconv.Atoi(matches[2])
		clue.loc.y, _ = strconv.Atoi(matches[3])

		clue.resolved = true
	case offsetRE.MatchString(spec):
		// specTypeOffset
		clue.specType = specTypeOffset

		matches := offsetRE.FindStringSubmatch(spec)

		clue.name = matches[1]
		clue.loc.x, _ = strconv.Atoi(matches[3])
		if matches[2] == "-" {
			clue.loc.x *= -1
		}
		clue.loc.y, _ = strconv.Atoi(matches[5])
		if matches[4] == "-" {
			clue.loc.y *= -1
		}
		clue.refClue1 = &Clue{
			name: matches[6],
		}

	case betweenRE.MatchString(spec):
		// specTypeBetween
		clue.specType = specTypeBetween

		matches := betweenRE.FindStringSubmatch(spec)
		clue.name = matches[1]
		clue.refClue1 = &Clue{
			name: matches[2],
		}
		clue.refClue2 = &Clue{
			name: matches[3],
		}
	default:
		panic(fmt.Sprintf("Invalid Clue Specification: [%s]", spec))
	}

	return &clue
}

func (clue *Clue) Resolve(cs *ClueSet) {
	if !clue.resolved {
		switch clue.specType {
		case specTypeExact:
			// NoOp - Should be resolved from the start
		case specTypeOffset:
			if !clue.refClue1.resolved {
				refClue := cs.LookupClue(clue.refClue1.name)
				if refClue != nil {
					clue.refClue1 = refClue
					clue.refClue1.Resolve(cs)
				} else {
					break
					// panic(
					// 	fmt.Sprintf("ERR: Referenced Clue Not Found: [%s]", clue.refClue1.name),
					// )
				}

				clue.loc.x += clue.refClue1.loc.x
				clue.loc.y += clue.refClue1.loc.y
				clue.resolved = true
			}
		case specTypeBetween:
			if !clue.refClue1.resolved {
				refClue := cs.LookupClue(clue.refClue1.name)
				if refClue != nil {
					clue.refClue1 = refClue
					clue.refClue1.Resolve(cs)
				} else {
					break
					// panic(
					// 	fmt.Sprintf("ERR: Referenced Clue Not Found: [%s]", clue.refClue1.name),
					// )
				}
			}

			if !clue.refClue2.resolved {
				refClue := cs.LookupClue(clue.refClue2.name)
				if refClue != nil {
					clue.refClue2 = refClue
					clue.refClue2.Resolve(cs)
				} else {
					break
					// panic(
					// 	fmt.Sprintf("ERR: Referenced Clue Not Found: [%s]", clue.refClue2.name),
					// )
				}
			}

			clue.loc = clue.refClue1.loc.MidPointTo(&clue.refClue2.loc)
			clue.resolved = true
		}
	}
}
