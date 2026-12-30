package day13

import "fmt"

type Person struct {
	Name  string
	rules map[string]*Rule
}

var guestList map[string]*Person = make(map[string]*Person)

func NewPerson(name string) *Person {
	var person *Person

	person = &Person{
		Name:  name,
		rules: make(map[string]*Rule),
	}

	guestList[name] = person

	return person
}

func (person *Person) addRule(rule *Rule) {
	person.rules[rule.person.Name] = rule
}

func GetPerson(name string) *Person {
	var person *Person

	if guest, exists := guestList[name]; exists {
		person = guest
	} else {
		person = NewPerson(name)
	}

	return person
}

func (person *Person) GetRule(name string) *Rule {
	return person.rules[name]
}

func (person *Person) String() string {
	var output string

	output = fmt.Sprintf("%s\n", person.Name)

	for _, rule := range person.rules {
		output += fmt.Sprintf("  -> %s %d\n", rule.person.Name, rule.delta)
	}

	return output
}
