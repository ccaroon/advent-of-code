package day13

import (
	"regexp"
	"strconv"
)

const (
	Gain = "gain"
	Lose = "lose"
)

type Rule struct {
	person *Person
	delta  int
}

// Alice would gain 54 happiness units by sitting next to Bob.
// Alice would lose 79 happiness units by sitting next to Carol.

var ruleRE *regexp.Regexp = regexp.MustCompile(`(\w+) would (gain|lose) (\d+) happiness units by sitting next to (\w+)`)

func ParseRule(ruleDesc string) {
	var rule Rule

	matches := ruleRE.FindStringSubmatch(ruleDesc)

	person := GetPerson(matches[1])
	action := matches[2]
	amount, _ := strconv.Atoi(matches[3])
	otherPerson := GetPerson(matches[4])

	if action == Lose {
		amount *= -1
	}

	rule = Rule{
		person: otherPerson,
		delta:  amount,
	}

	person.addRule(&rule)
}
